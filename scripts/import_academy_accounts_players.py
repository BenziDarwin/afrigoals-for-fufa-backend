"""Provision scoped academy managers and sourced historical squad records.

Dry-run by default. Applying requires --actor-id and AFRIGOALS_ACADEMY_PASSWORD.
Existing accounts and players are preserved; conflicting identities abort the transaction.
No match lineups are inferred from squad lists or goalscorer reports.
"""
import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import unicodedata
from urllib.parse import unquote, urlparse

ROOT = Path(__file__).resolve().parents[1]
MANIFEST = ROOT / 'scripts/data/fufa_academies_2026_players.json'


def account_email(name):
    local = re.sub(r'[^a-z0-9]', '', unicodedata.normalize('NFKD', name).encode('ascii', 'ignore').decode().lower())
    if not local or len(local) > 64:
        raise ValueError('Academy name cannot form a valid account email')
    return local + '@gmail.com'


def validate(data):
    teams = data['teams']
    if len(set(teams)) != len(teams) or len({account_email(t) for t in teams}) != len(teams):
        raise ValueError('Duplicate team or generated account email')
    seen = set()
    for p in data['players']:
        key = (p['team'], ' '.join(sorted(p['name'].casefold().split())))
        if p['team'] not in teams or len(p['name'].split()) < 2 or key in seen:
            raise ValueError('Unknown team, incomplete identity or duplicate player')
        seen.add(key)
        if p['position'] not in ('', 'Goalkeeper', 'Defender', 'Midfielder', 'Forward'):
            raise ValueError('Invalid position')
        if not p['sources'] or any(urlparse(s).scheme != 'https' for s in p['sources']):
            raise ValueError('Each player needs a source')
    return data


def literal(value):
    return "'" + str(value).replace("'", "''") + "'"


def import_sql(data, actor_id, password):
    if len(password) < 8 or len(password.encode()) > 72:
        raise ValueError('Password must be 8–72 bytes')
    payload = dict(data, accounts=[{'team': t, 'email': account_email(t)} for t in data['teams']])
    return """BEGIN;
SET LOCAL lock_timeout='5s';
SET LOCAL statement_timeout='60s';
SELECT pg_advisory_xact_lock(hashtextextended('fufa-academy-accounts-players',0));
DO $seed$
DECLARE
 d jsonb := __PAYLOAD__::jsonb;
 actor bigint := __ACTOR__;
 seed_password text := __PASSWORD__;
 league_key bigint; team_key bigint; organisation_key bigint; user_key bigint; player_key bigint;
 item jsonb; existing_user record; existing_player record; identity_count integer;
BEGIN
 IF NOT EXISTS(SELECT 1 FROM users WHERE id=actor AND role='afrigoals_admin' AND deleted_at IS NULL) THEN
  RAISE EXCEPTION 'Import requires an existing platform administrator';
 END IF;
 SELECT count(*) INTO identity_count FROM leagues WHERE name=d->>'competition' AND competition_type='academy' AND deleted_at IS NULL;
 IF identity_count<>1 THEN RAISE EXCEPTION 'Expected one academy competition'; END IF;
 SELECT id INTO league_key FROM leagues WHERE name=d->>'competition' AND competition_type='academy' AND deleted_at IS NULL;
 FOR item IN SELECT value FROM jsonb_array_elements(d->'accounts') LOOP
  SELECT count(*) INTO identity_count FROM clubs c JOIN club_leagues cl ON cl.club_id=c.id JOIN organisations o ON o.id=c.organisation_id
   WHERE c.name=item->>'team' AND c.deleted_at IS NULL AND cl.league_id=league_key AND o.kind='academy';
  IF identity_count<>1 THEN RAISE EXCEPTION 'Missing or ambiguous academy team: %',item->>'team'; END IF;
  SELECT c.id,c.organisation_id INTO team_key,organisation_key FROM clubs c JOIN club_leagues cl ON cl.club_id=c.id
   WHERE c.name=item->>'team' AND c.deleted_at IS NULL AND cl.league_id=league_key;
  SELECT * INTO existing_user FROM users WHERE lower(email)=item->>'email' FOR UPDATE;
  IF FOUND THEN
   IF existing_user.deleted_at IS NOT NULL OR existing_user.role<>'club_manager' OR existing_user.club_id IS DISTINCT FROM team_key OR existing_user.league_id IS DISTINCT FROM league_key THEN
    RAISE EXCEPTION 'Account email already belongs to another scope: %',item->>'email';
   END IF;
   user_key:=existing_user.id;
  ELSE
   INSERT INTO users(uuid,email,password,role,club_id,league_id,full_name,created_at,updated_at)
    VALUES(gen_random_uuid(),item->>'email',crypt(seed_password,gen_salt('bf',10)),'club_manager',team_key,league_key,(item->>'team')||' Manager',now(),now()) RETURNING id INTO user_key;
   INSERT INTO access_audits(actor_id,action,resource_type,resource_id,purpose,outcome)
    VALUES(actor,'academy_manager_provisioned','user',user_key,d->>'import_key','allowed');
  END IF;
  IF NOT EXISTS(SELECT 1 FROM role_grants WHERE user_id=user_key AND role='club_manager' AND club_id=team_key AND revoked_at IS NULL AND starts_at<=now() AND (ends_at IS NULL OR ends_at>now())) THEN
   INSERT INTO role_grants(user_id,role,club_id,starts_at,granted_by,source) VALUES(user_key,'club_manager',team_key,now(),actor,d->>'import_key');
  END IF;
 END LOOP;
 FOR item IN SELECT value FROM jsonb_array_elements(d->'players') LOOP
  SELECT c.id INTO team_key FROM clubs c JOIN club_leagues cl ON cl.club_id=c.id WHERE c.name=item->>'team' AND c.deleted_at IS NULL AND cl.league_id=league_key;
  SELECT count(*) INTO identity_count FROM players p WHERE p.club_id=team_key AND p.deleted_at IS NULL
   AND (lower(btrim(p.name))=lower(item->>'name') OR lower(btrim(p.name)) IN (SELECT lower(value) FROM jsonb_array_elements_text(item->'aliases')));
  IF identity_count>1 THEN RAISE EXCEPTION 'Ambiguous existing player: %',item->>'name'; END IF;
  SELECT * INTO existing_player FROM players p WHERE p.club_id=team_key AND p.deleted_at IS NULL
   AND (lower(btrim(p.name))=lower(item->>'name') OR lower(btrim(p.name)) IN (SELECT lower(value) FROM jsonb_array_elements_text(item->'aliases'))) FOR UPDATE;
  IF FOUND THEN player_key:=existing_player.id;
  ELSE
   -- Same name elsewhere requires human identity/transfer review, never a silent move.
   IF EXISTS(SELECT 1 FROM players p WHERE p.deleted_at IS NULL AND p.club_id IS DISTINCT FROM team_key AND
    (lower(btrim(p.name))=lower(item->>'name') OR lower(btrim(p.name)) IN (SELECT lower(value) FROM jsonb_array_elements_text(item->'aliases')))) THEN
    RAISE EXCEPTION 'Player identity exists in another team: %',item->>'name';
   END IF;
   INSERT INTO players(uuid,club_id,name,position,created_at,updated_at)
    VALUES(gen_random_uuid(),team_key,item->>'name',item->>'position',now(),now()) RETURNING id INTO player_key;
   INSERT INTO access_audits(actor_id,action,resource_type,resource_id,purpose,outcome)
    VALUES(actor,'historical_academy_player_import','player',player_key,(d->>'import_key')||' | '||(item->'sources')::text,'allowed');
  END IF;
  INSERT INTO player_passports(player_id,registered_name,verification_status,verification_source,updated_by)
   VALUES(player_key,item->>'name','unverified',jsonb_build_object('import_key',d->>'import_key','sources',item->'sources','aliases',item->'aliases','coverage',d->>'coverage_note')::text,actor)
   ON CONFLICT(player_id) DO NOTHING;
 END LOOP;
END $seed$;
COMMIT;
""".replace('__PAYLOAD__', literal(json.dumps(payload, ensure_ascii=False))).replace('__ACTOR__', str(int(actor_id))).replace('__PASSWORD__', literal(password))


def database_env():
    env = os.environ.copy()
    configured = env.get('DATABASE_URL')
    if not configured:
        match = re.search(r'^\s*DATABASE_URL\s*=\s*(.+)$', (ROOT / '.env').read_text(encoding='utf-8'), re.M)
        if not match:
            raise ValueError('DATABASE_URL missing')
        configured = match.group(1).strip().strip('"').strip("'")
    u = urlparse(configured)
    env.update(PGHOST=u.hostname, PGPORT=str(u.port or 5432), PGUSER=unquote(u.username), PGPASSWORD=unquote(u.password or ''), PGDATABASE=u.path.lstrip('/'), PGSSLMODE='require', PGCONNECT_TIMEOUT='15')
    return env


def run_sql(sql):
    try:
        result = subprocess.run(['psql', '-X', '-q', '-v', 'ON_ERROR_STOP=1', '-P', 'pager=off'], input=sql, text=True, encoding='utf-8', env=database_env(), capture_output=True, timeout=90)
    except subprocess.TimeoutExpired:
        raise RuntimeError('Database operation timed out; connection details withheld') from None
    if result.returncode:
        # psql error context can echo the DO body containing the temporary password.
        raise RuntimeError('Database operation failed; transaction rolled back. Inspect scope conflicts with a read-only query.')
    return result.stdout


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--apply', action='store_true')
    parser.add_argument('--actor-id', type=int)
    args = parser.parse_args()
    data = validate(json.loads(MANIFEST.read_text(encoding='utf-8')))
    print(f"Validated {len(data['teams'])} manager accounts and {len(data['players'])} sourced players.")
    if not args.apply:
        print('Dry-run only; no changes. Match starting XIs are not inferred.')
        return
    password = os.environ.get('AFRIGOALS_ACADEMY_PASSWORD', '')
    if not args.actor_id or not password:
        parser.error('--actor-id and AFRIGOALS_ACADEMY_PASSWORD are required')
    run_sql(import_sql(data, args.actor_id, password))
    print('Committed academy managers and historical squad records. Existing credentials were not overwritten.')


if __name__ == '__main__':
    main()
