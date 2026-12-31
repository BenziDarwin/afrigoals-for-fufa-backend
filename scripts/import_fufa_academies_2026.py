"""Import sourced FUFA academy history into canonical records; default is validation only."""
import argparse
import datetime as dt
import json
import os
from pathlib import Path
import re
import subprocess
from urllib.parse import urlparse, unquote

ROOT = Path(__file__).resolve().parents[1]
MANIFEST = ROOT / 'scripts/data/fufa_academies_2026.json'

def validate(data):
    teams = data['teams']
    names = {t['name'] for t in teams}
    if len(names) != len(teams):
        raise ValueError('Duplicate academy names')
    groups = {t['name']: t['group'] for t in teams}
    seen = set()
    for source in data['sources'].values():
        if urlparse(source).scheme != 'https':
            raise ValueError('Sources must use HTTPS')
    for match in data['matches']:
        if match['home'] not in names or match['away'] not in names or match['home'] == match['away']:
            raise ValueError('Invalid match teams')
        day = dt.date.fromisoformat(match['date'])
        if not dt.date.fromisoformat(data['starts_on']) <= day <= dt.date.fromisoformat(data['ends_on']):
            raise ValueError('Match outside season')
        if match['kickoff']:
            dt.time.fromisoformat(match['kickoff'])
        scores = [match['home_score'], match['away_score']]
        if any(x is None for x in scores) and not all(x is None for x in scores):
            raise ValueError('Both scores must be known or unknown')
        if any(x is not None and (type(x) is not int or x < 0) for x in scores):
            raise ValueError('Invalid score')
        if match['source'] not in data['sources']:
            raise ValueError('Missing source')
        if match['stage'] == 'group' and not (groups[match['home']] == groups[match['away']] == match['group']):
            raise ValueError('Cross-group fixture')
        key = (match['date'], tuple(sorted((match['home'], match['away']))))
        if key in seen:
            raise ValueError('Duplicate match')
        seen.add(key)
    return data

def import_sql(data, actor_id):
    payload = json.dumps(data, ensure_ascii=False).replace("'", "''")
    return """BEGIN;
SET LOCAL lock_timeout='5s';
SET LOCAL statement_timeout='60s';
SELECT pg_advisory_xact_lock(hashtextextended('fufa-academies-2026-import',0));
LOCK TABLE public.leagues,public.organisations,public.clubs,public.matches IN SHARE ROW EXCLUSIVE MODE;
DO $import$
DECLARE
 d jsonb := '__PAYLOAD__'::jsonb;
 actor bigint := __ACTOR__;
 league_key bigint;
 season_key bigint;
 organisation_key bigint;
 home_key bigint;
 away_key bigint;
 match_key bigint;
 club_key bigint;
 row_data jsonb;
 existing_record record;
 match_date timestamptz;
 hs integer;
 aws integer;
 winner_key bigint;
 existing_count integer;
BEGIN
 IF NOT EXISTS(SELECT 1 FROM users WHERE id=actor AND role='afrigoals_admin' AND deleted_at IS NULL) THEN RAISE EXCEPTION 'Import actor must be an existing platform administrator';END IF;
 SELECT count(*) INTO existing_count FROM leagues WHERE lower(btrim(name))=lower(d->>'competition') AND deleted_at IS NULL;
 IF existing_count>1 THEN RAISE EXCEPTION 'Ambiguous competition identity; resolve duplicates before importing';END IF;
 SELECT id INTO league_key FROM leagues WHERE lower(btrim(name))=lower(d->>'competition') AND deleted_at IS NULL;
 IF league_key IS NULL THEN
  INSERT INTO leagues(uuid,name,country,country_code,description,competition_type,competition_format,signup_enabled,created_at,updated_at)
  VALUES(gen_random_uuid(),d->>'competition','Uganda','UG','Historical 2026 pilot. Partial, source-linked fixtures and results; Kampala and Buganda groups followed by a final.','academy','groups_knockout',false,now(),now()) RETURNING id INTO league_key;
 ELSIF NOT EXISTS(SELECT 1 FROM leagues WHERE id=league_key AND competition_type='academy' AND country_code='UG') THEN RAISE EXCEPTION 'Existing competition does not match academy import';END IF;
 SELECT id INTO season_key FROM competition_seasons WHERE league_id=league_key AND lower(name)=lower(d->>'season');
 IF season_key IS NULL THEN
  INSERT INTO competition_seasons(league_id,name,starts_on,ends_on,created_by,competition_format,points_for_win,points_for_draw,points_for_loss,bonus_win_margin,bonus_win_points,historical_import)
  VALUES(league_key,d->>'season',(d->>'starts_on')::date,(d->>'ends_on')::date,actor,'groups_knockout',3,1,0,2,1,d) RETURNING id INTO season_key;
 ELSIF NOT EXISTS(SELECT 1 FROM competition_seasons WHERE id=season_key AND historical_import=d) THEN RAISE EXCEPTION 'Existing season was not created by this import; review manually';END IF;
 FOR row_data IN SELECT value FROM jsonb_array_elements(d->'teams') LOOP
  INSERT INTO organisations(name,kind,country_code,created_by) VALUES(row_data->>'name','academy','UG',actor) ON CONFLICT DO NOTHING;
  SELECT id INTO organisation_key FROM organisations WHERE name=row_data->>'name' AND kind='academy' AND country_code='UG';
  SELECT count(*) INTO existing_count FROM clubs WHERE lower(name)=lower(row_data->>'name') AND deleted_at IS NULL;
  IF existing_count>1 THEN RAISE EXCEPTION 'Ambiguous academy team identity';END IF;
  SELECT id INTO club_key FROM clubs WHERE lower(name)=lower(row_data->>'name') AND deleted_at IS NULL;
  IF club_key IS NULL THEN
   INSERT INTO clubs(uuid,name,country,country_code,team_type,is_external,organisation_id,created_at,updated_at)
   VALUES(gen_random_uuid(),row_data->>'name','Uganda','UG','club',false,organisation_key,now(),now()) RETURNING id INTO club_key;
  ELSIF NOT EXISTS(SELECT 1 FROM clubs WHERE id=club_key AND organisation_id=organisation_key) THEN RAISE EXCEPTION 'Existing team has a different organisation; review manually';END IF;
  INSERT INTO club_leagues(club_id,league_id) VALUES(club_key,league_key) ON CONFLICT DO NOTHING;
 END LOOP;
 INSERT INTO age_categories(season_id,name) VALUES(season_key,'Born in 2011 or 2012') ON CONFLICT DO NOTHING;
 FOR row_data IN SELECT value FROM jsonb_array_elements(d->'matches') LOOP
  SELECT id INTO home_key FROM clubs WHERE name=row_data->>'home' AND deleted_at IS NULL;
  SELECT id INTO away_key FROM clubs WHERE name=row_data->>'away' AND deleted_at IS NULL;
  match_date:=((row_data->>'date')||' '||COALESCE(row_data->>'kickoff','00:00')||':00+03')::timestamptz;
  hs:=(row_data->>'home_score')::integer;aws:=(row_data->>'away_score')::integer;
  SELECT count(*) INTO existing_count FROM matches WHERE league_id=league_key AND home_club_id=home_key AND away_club_id=away_key AND (date AT TIME ZONE 'Africa/Kampala')::date=(row_data->>'date')::date AND deleted_at IS NULL;
  IF existing_count>1 THEN RAISE EXCEPTION 'Duplicate existing fixture';END IF;
  SELECT * INTO existing_record FROM matches WHERE league_id=league_key AND home_club_id=home_key AND away_club_id=away_key AND (date AT TIME ZONE 'Africa/Kampala')::date=(row_data->>'date')::date AND deleted_at IS NULL;
  IF NOT FOUND THEN
   INSERT INTO matches(uuid,home_club_id,away_club_id,league_id,date,score_home,score_away,kickoff_confirmed,created_at,updated_at)
   VALUES(gen_random_uuid(),home_key,away_key,league_key,match_date,hs,aws,row_data->>'kickoff' IS NOT NULL,now(),now()) RETURNING id INTO match_key;
  ELSE
   match_key:=existing_record.id;
   IF existing_record.score_home IS DISTINCT FROM hs OR existing_record.score_away IS DISTINCT FROM aws THEN RAISE EXCEPTION 'Existing fixture has different results; refusing to overwrite';END IF;
  END IF;
  winner_key:=NULL;
  IF row_data->>'stage'='knockout' THEN winner_key:=CASE WHEN hs>aws THEN home_key WHEN aws>hs THEN away_key ELSE NULL END;END IF;
  INSERT INTO competition_fixture_slots(season_id,match_id,stage,group_name,round_number,round_name,bracket_slot,winner_club_id)
  VALUES(season_key,match_key,row_data->>'stage',COALESCE(row_data->>'group',''),(row_data->>'round_number')::integer,
   CASE WHEN row_data->>'stage'='knockout' THEN 'Final' WHEN row_data->>'round_number'='1' THEN 'Opening matches (22-29 March)' WHEN row_data->>'round_number'='2' THEN 'Second-round opening schedule' ELSE 'Recorded matches - 30 August' END,
   (row_data->>'bracket_slot')::integer,winner_key) ON CONFLICT(match_id) DO NOTHING;
  IF NOT EXISTS(SELECT 1 FROM competition_fixture_slots WHERE match_id=match_key AND season_id=season_key AND stage=row_data->>'stage' AND group_name=COALESCE(row_data->>'group','')) THEN RAISE EXCEPTION 'Existing fixture has incompatible season assignment';END IF;
 END LOOP;
 IF NOT EXISTS(SELECT 1 FROM access_audits WHERE action='historical_competition_import' AND resource_type='competition_season' AND resource_id=season_key AND purpose=d->>'import_key') THEN
  INSERT INTO access_audits(actor_id,action,resource_type,resource_id,purpose,outcome) VALUES(actor,'historical_competition_import','competition_season',season_key,d->>'import_key','allowed');
 END IF;
 RAISE NOTICE 'Imported/verified competition %, season %',league_key,season_key;
END $import$;
SELECT l.id AS league_id,s.id AS season_id,s.name,count(f.match_id) AS fixtures,count(m.score_home) AS results FROM competition_seasons s JOIN leagues l ON l.id=s.league_id JOIN competition_fixture_slots f ON f.season_id=s.id JOIN matches m ON m.id=f.match_id WHERE s.historical_import->>'import_key'='fufa-academies-2026-verified-v1' GROUP BY l.id,s.id,s.name;
COMMIT;
""".replace('__PAYLOAD__', payload).replace('__ACTOR__', str(int(actor_id)))

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--apply',action='store_true')
    parser.add_argument('--actor-id',type=int)
    args=parser.parse_args()
    data=validate(json.loads(MANIFEST.read_text(encoding='utf-8')))
    print(f"Validated {len(data['teams'])} academies and {len(data['matches'])} sourced fixtures.")
    if not args.apply:
        print('No database changes. Use --apply --actor-id <existing administrator ID> to import.')
        return
    if not args.actor_id:
        parser.error('--actor-id is required for an attributed database import')
    env=os.environ.copy()
    configured=env.get('DATABASE_URL')
    if not configured:
        match=re.search(r'^\s*DATABASE_URL\s*=\s*(.+)$',(ROOT/'.env').read_text(encoding='utf-8'),re.M)
        if not match:
            parser.error('DATABASE_URL is missing')
        configured=match.group(1).strip().strip('"').strip("'")
    url=urlparse(configured)
    env.update(PGHOST=url.hostname,PGPORT=str(url.port or 5432),PGUSER=unquote(url.username),PGPASSWORD=unquote(url.password or ''),PGDATABASE=url.path.lstrip('/'),PGSSLMODE='require',PGCONNECT_TIMEOUT='15')
    result=subprocess.run(['psql','-X','-v','ON_ERROR_STOP=1','-P','pager=off'],input=import_sql(data,args.actor_id),text=True,encoding='utf-8',env=env,capture_output=True,timeout=90)
    print((result.stdout+result.stderr).replace(configured,'[database URL redacted]'))
    raise SystemExit(result.returncode)

if __name__=='__main__':
    main()
