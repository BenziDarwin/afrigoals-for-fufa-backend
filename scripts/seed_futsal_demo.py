"""Clearly labelled, idempotent futsal demonstration data. Dry-run by default."""
import argparse
import csv
import json
import os
from pathlib import Path
import uuid
from import_academy_accounts_players import run_sql, literal

ROOT=Path(__file__).resolve().parents[1]
KEY='afrigoals-futsal-demo-v1'
def identity(value):
    return str(uuid.uuid5(uuid.NAMESPACE_URL,KEY+'/'+value))

def manifest():
    settings={'starting_players':5,'period_minutes':20,'periods':2,'maximum_substitutes':9,'rolling_substitutions':True,'stopped_clock':True,'pitch_length_m':40,'pitch_width_m':20}
    teams=[]
    positions=['Goalkeeper','Fixo','Ala','Ala','Pivot','Goalkeeper','Fixo','Ala','Pivot','Universal']
    for city in ['Kampala','Entebbe','Wakiso','Jinja']:
        name=f'Demo {city} Futsal'
        teams.append({'uuid':identity(city),'name':name,'email':f'demo{city.lower()}futsal@gmail.com','players':[{'uuid':identity(city+'/player/'+str(n)),'name':f'Demo {city} Player {n:02}','number':n,'position':position} for n,position in enumerate(positions,1)]})
    accounts=[{'email':t['email'],'name':t['name']+' Manager','role':'club_manager','club_uuid':t['uuid']} for t in teams]
    accounts.extend([{'email':'demofutsalleague@gmail.com','name':'Demo Futsal League Manager','role':'league'}, {'email':'demofutsalanalyst@gmail.com','name':'Demo Futsal Analyst','role':'data_analyst'}, {'email':'demofutsalcoach@gmail.com','name':'Demo Futsal Coach','role':'coach','club_uuid':teams[0]['uuid']}])
    games=[]
    for index,(h,a,hs,aws,offset) in enumerate([(0,1,3,1,-3),(2,3,2,2,-2),(0,2,4,2,-1),(1,3,None,None,1),(0,3,None,None,2),(1,2,None,None,3)],1):
        events=[]
        for side,team_index,score in [('home',h,hs),('away',a,aws)]:
            if score is None: continue
            team=teams[team_index];opponent=teams[a if side=='home' else h]
            for n in range(8):
                successful=n<6
                events.append({'uuid':identity(f'game/{index}/{side}/pass/{n}'),'type':'pass','team_uuid':team['uuid'],'player_uuid':team['players'][1+n%4]['uuid'],'secondary_uuid':(team['players'][(n+2)%4+1] if successful else opponent['players'][2])['uuid'],'secondary_role':'RECEIVER' if successful else 'OPPONENT','time':60+n*55+(15 if side=='away' else 0),'x':20+n*6,'y':25+n%3*20,'end_x':35+n*6,'end_y':35+n%3*15,'outcome':'SUCCESSFUL' if successful else 'UNSUCCESSFUL'})
            for n in range(6):
                events.append({'uuid':identity(f'game/{index}/{side}/shot/{n}'),'type':'shot','team_uuid':team['uuid'],'player_uuid':team['players'][4]['uuid'],'secondary_uuid':opponent['players'][0]['uuid'],'secondary_role':'GOALKEEPER','time':650+n*70,'x':75+n,'y':30+n*5,'outcome':'SAVED'})
            for n in range(score):
                events.append({'uuid':identity(f'game/{index}/{side}/goal/{n}'),'type':'goal','team_uuid':team['uuid'],'player_uuid':team['players'][4]['uuid'],'secondary_uuid':team['players'][3]['uuid'],'secondary_role':'ASSISTER','time':1100+n*150,'x':90,'y':50,'outcome':'GOAL'})
        for event in events:
            event['pitch_zone']='defensive_third' if event['x']<100/3 else 'middle_third' if event['x']<200/3 else 'attacking_third'
            direction='LEFT_TO_RIGHT' if event['team_uuid']==teams[h]['uuid'] else 'RIGHT_TO_LEFT'
            if event['time']>1200: direction='RIGHT_TO_LEFT' if direction=='LEFT_TO_RIGHT' else 'LEFT_TO_RIGHT'
            event['direction']=direction
            if direction=='RIGHT_TO_LEFT':
                event['x']=100-event['x']
                if 'end_x' in event:event['end_x']=100-event['end_x']
        games.append({'uuid':identity(f'game/{index}'),'home_uuid':teams[h]['uuid'],'away_uuid':teams[a]['uuid'],'home_score':hs,'away_score':aws,'offset':offset,'round':(index+1)//2,'slot':index,'events':events})
    return {'key':KEY,'league_uuid':identity('league'),'league_name':'Demo Afrigoals Futsal League','settings':settings,'teams':teams,'accounts':accounts,'games':games}

def seed_sql(data,actor,password):
    if len(password)<8 or len(password.encode())>72: raise ValueError('Password must be 8–72 bytes')
    return """BEGIN;
SET LOCAL lock_timeout='5s'; SET LOCAL statement_timeout='60s';
SELECT pg_advisory_xact_lock(hashtextextended('afrigoals-futsal-demo-v1',0));
DO $demo$
DECLARE d jsonb:=__DATA__::jsonb;actor bigint:=__ACTOR__;pw text:=__PASSWORD__;
 league_key bigint; season_key bigint;team_key bigint;home_key bigint;away_key bigint;user_key bigint;analyst_key bigint;player_key bigint;second_key bigint;match_key bigint;formation_key bigint;event_key bigint;
 team jsonb;person jsonb;account jsonb;game jsonb;event jsonb;side_key bigint;position_index integer;recorded_role text;
BEGIN
 IF NOT EXISTS(SELECT 1 FROM users WHERE id=actor AND role='afrigoals_admin' AND deleted_at IS NULL) THEN RAISE EXCEPTION 'Existing administrator required';END IF;
 SELECT id INTO league_key FROM leagues WHERE uuid=(d->>'league_uuid')::uuid AND deleted_at IS NULL;
 IF league_key IS NULL THEN
  IF EXISTS(SELECT 1 FROM leagues WHERE name=d->>'league_name' AND deleted_at IS NULL) THEN RAISE EXCEPTION 'Demo name conflicts with another competition';END IF;
  INSERT INTO leagues(uuid,name,country,country_code,description,competition_type,competition_format,signup_enabled,discipline,game_settings,created_at,updated_at)
   VALUES((d->>'league_uuid')::uuid,d->>'league_name','Uganda','UG','DEMO: fictional futsal teams, players, fixtures and event statistics for testing.','club','league',true,'futsal',d->'settings',now(),now()) RETURNING id INTO league_key;
 END IF;
 IF NOT EXISTS(SELECT 1 FROM leagues WHERE id=league_key AND discipline='futsal') THEN RAISE EXCEPTION 'Demo identity has incompatible discipline';END IF;
 SELECT id INTO season_key FROM competition_seasons WHERE league_id=league_key AND name='Demo season';
 IF season_key IS NULL THEN
  INSERT INTO competition_seasons(league_id,name,starts_on,ends_on,created_by,competition_format,historical_import)
   VALUES(league_key,'Demo season',CURRENT_DATE-30,CURRENT_DATE+90,actor,'league',jsonb_build_object('demo',true,'import_key',d->>'key','public_note','DEMO: all fixtures, players and event statistics in this competition are fictional test data.')) RETURNING id INTO season_key;
 END IF;
 FOR team IN SELECT value FROM jsonb_array_elements(d->'teams') LOOP
  SELECT id INTO team_key FROM clubs WHERE uuid=(team->>'uuid')::uuid AND deleted_at IS NULL;
  IF team_key IS NULL THEN
   IF EXISTS(SELECT 1 FROM clubs WHERE name=team->>'name' AND deleted_at IS NULL) THEN RAISE EXCEPTION 'Demo team name conflict';END IF;
   INSERT INTO clubs(uuid,name,country,country_code,team_type,discipline,is_external,created_at,updated_at) VALUES((team->>'uuid')::uuid,team->>'name','Uganda','UG','club','futsal',false,now(),now()) RETURNING id INTO team_key;
  END IF;
  INSERT INTO club_leagues(club_id,league_id) VALUES(team_key,league_key) ON CONFLICT DO NOTHING;
  FOR person IN SELECT value FROM jsonb_array_elements(team->'players') LOOP
   SELECT id INTO player_key FROM players WHERE uuid=(person->>'uuid')::uuid AND deleted_at IS NULL;
   IF player_key IS NULL THEN
    INSERT INTO players(uuid,club_id,name,jersey_number,position,date_of_birth,nationality,country_code,created_at,updated_at)
     VALUES((person->>'uuid')::uuid,team_key,person->>'name',(person->>'number')::int,person->>'position','2000-01-01','Uganda','UG',now(),now()) RETURNING id INTO player_key;
   END IF;
  END LOOP;
 END LOOP;
 FOR account IN SELECT value FROM jsonb_array_elements(d->'accounts') LOOP
  team_key:=NULL;
  IF account ? 'club_uuid' THEN SELECT id INTO team_key FROM clubs WHERE uuid=(account->>'club_uuid')::uuid AND deleted_at IS NULL;END IF;
  SELECT id,role INTO user_key,recorded_role FROM users WHERE email=account->>'email';
  IF user_key IS NULL THEN
   INSERT INTO users(uuid,email,password,role,club_id,league_id,full_name,created_at,updated_at)
    VALUES(gen_random_uuid(),account->>'email',crypt(pw,gen_salt('bf',10)),account->>'role',team_key,league_key,account->>'name',now(),now()) RETURNING id INTO user_key;
  ELSIF NOT EXISTS(SELECT 1 FROM users WHERE id=user_key AND role=account->>'role' AND club_id IS NOT DISTINCT FROM team_key AND league_id=league_key AND deleted_at IS NULL) THEN RAISE EXCEPTION 'Demo email conflicts with another account';END IF;
  IF NOT EXISTS(SELECT 1 FROM role_grants WHERE user_id=user_key AND role=account->>'role' AND revoked_at IS NULL AND ((team_key IS NOT NULL AND club_id=team_key) OR (team_key IS NULL AND league_id=league_key))) THEN
   INSERT INTO role_grants(user_id,role,club_id,league_id,starts_at,granted_by,source) VALUES(user_key,account->>'role',team_key,CASE WHEN team_key IS NULL THEN league_key ELSE NULL END,now(),actor,d->>'key');
  END IF;
 END LOOP;
 SELECT id INTO analyst_key FROM users WHERE email='demofutsalanalyst@gmail.com';
 FOR game IN SELECT value FROM jsonb_array_elements(d->'games') LOOP
  SELECT id INTO home_key FROM clubs WHERE uuid=(game->>'home_uuid')::uuid AND deleted_at IS NULL;
  SELECT id INTO away_key FROM clubs WHERE uuid=(game->>'away_uuid')::uuid AND deleted_at IS NULL;
  SELECT id INTO match_key FROM matches WHERE uuid=(game->>'uuid')::uuid AND deleted_at IS NULL;
  IF match_key IS NULL THEN
   INSERT INTO matches(uuid,league_id,home_club_id,away_club_id,date,score_home,score_away,kickoff_confirmed,discipline,game_settings,created_at,updated_at)
    VALUES((game->>'uuid')::uuid,league_key,home_key,away_key,((CURRENT_DATE+(game->>'offset')::int)+time '18:00') AT TIME ZONE 'Africa/Kampala',(game->>'home_score')::int,(game->>'away_score')::int,true,'futsal',d->'settings',now(),now()) RETURNING id INTO match_key;
  END IF;
  INSERT INTO competition_fixture_slots(season_id,match_id,stage,group_name,round_number,round_name,bracket_slot)
   SELECT season_key,match_key,'league','',(game->>'round')::int,'Demo matchday '||(game->>'round'),(game->>'slot')::int WHERE NOT EXISTS(SELECT 1 FROM competition_fixture_slots WHERE match_id=match_key);
  IF game->>'home_score' IS NOT NULL AND game->>'away_score' IS NOT NULL THEN
   INSERT INTO match_publications(match_id,headline,summary,media_notes,published_by,published_at)
    SELECT match_key,'DEMO: synthetic futsal result','Fictional match, players and event statistics for testing the Afrigoals futsal workflow.','Demo data only. No actual match video.',actor,now()-interval '1 second' WHERE NOT EXISTS(SELECT 1 FROM match_publications WHERE match_id=match_key);
  END IF;
  INSERT INTO match_analysts(match_id,user_id) VALUES(match_key,analyst_key) ON CONFLICT DO NOTHING;
  FOREACH side_key IN ARRAY ARRAY[home_key,away_key] LOOP
   SELECT id INTO formation_key FROM formations WHERE match_id=match_key AND club_id=side_key AND deleted_at IS NULL;
   IF formation_key IS NULL THEN
    INSERT INTO formations(uuid,match_id,club_id,formation,created_at,updated_at) VALUES(gen_random_uuid(),match_key,side_key,'1-2-1',now(),now()) RETURNING id INTO formation_key;
    FOR player_key,position_index IN SELECT id,jersey_number FROM players WHERE club_id=side_key AND deleted_at IS NULL ORDER BY jersey_number LOOP
     IF position_index<=5 THEN
      INSERT INTO lineup_players(uuid,formation_id,player_id,name,jersey_number,position,x,y,created_at,updated_at)
       SELECT gen_random_uuid(),formation_key,id,name,jersey_number,position,CASE jersey_number WHEN 3 THEN 25 WHEN 4 THEN 75 ELSE 50 END,CASE jersey_number WHEN 1 THEN 5 WHEN 2 THEN 28 WHEN 5 THEN 83 ELSE 55 END,now(),now() FROM players WHERE id=player_key;
     ELSE
      INSERT INTO substitutes(uuid,formation_id,player_id,name,jersey_number,position,created_at,updated_at) SELECT gen_random_uuid(),formation_key,id,name,jersey_number,position,now(),now() FROM players WHERE id=player_key;
     END IF;
    END LOOP;
    UPDATE formations SET captain_player_id=(SELECT id FROM players WHERE club_id=side_key AND jersey_number=2 AND deleted_at IS NULL) WHERE id=formation_key;
   END IF;
  END LOOP;
  FOR event IN SELECT value FROM jsonb_array_elements(game->'events') LOOP
   SELECT id INTO team_key FROM clubs WHERE uuid=(event->>'team_uuid')::uuid AND deleted_at IS NULL;
   SELECT id INTO player_key FROM players WHERE uuid=(event->>'player_uuid')::uuid AND deleted_at IS NULL;
   SELECT id INTO second_key FROM players WHERE uuid=(event->>'secondary_uuid')::uuid AND deleted_at IS NULL;
   SELECT id INTO event_key FROM analysis_events WHERE uuid=(event->>'uuid')::uuid;
   IF event_key IS NULL THEN
    INSERT INTO analysis_events(uuid,match_id,type,team_id,player_id,secondary_player_id,player_name,timestamp_seconds,match_clock_seconds,period,start_x,start_y,end_x,end_y,attacking_direction,pitch_zone,outcome,source,structured_version,confidence_score,created_by,updated_by,revision,notes,created_at,updated_at)
     SELECT (event->>'uuid')::uuid,match_key,event->>'type',team_key,player_key,second_key,p.name,(event->>'time')::float,(event->>'time')::int,CASE WHEN (event->>'time')::int>1200 THEN 2 ELSE 1 END,(event->>'x')::float,(event->>'y')::float,(event->>'end_x')::float,(event->>'end_y')::float,event->>'direction',event->>'pitch_zone',event->>'outcome','IMPORT',1,1,analyst_key,analyst_key,1,'DEMO synthetic futsal data; no real match video.',now(),now() FROM players p WHERE p.id=player_key RETURNING id INTO event_key;
    INSERT INTO event_participants(event_id,player_id,role) VALUES(event_key,player_key,'ACTOR'),(event_key,second_key,event->>'secondary_role');
   END IF;
  END LOOP;
 END LOOP;
 IF NOT EXISTS(SELECT 1 FROM access_audits WHERE action='futsal_demo_seed' AND resource_id=league_key) THEN INSERT INTO access_audits(actor_id,action,resource_type,resource_id,purpose,outcome) VALUES(actor,'futsal_demo_seed','league',league_key,d->>'key','allowed');END IF;
END $demo$;
COMMIT;
""".replace('__DATA__',literal(json.dumps(data))).replace('__ACTOR__',str(int(actor))).replace('__PASSWORD__',literal(password))

def main():
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('--apply',action='store_true');parser.add_argument('--actor-id',type=int);args=parser.parse_args();data=manifest()
    print(f"Demo: {len(data['teams'])} teams, 40 fictional players, {len(data['games'])} fixtures, {sum(len(g['events']) for g in data['games'])} simulated events, {len(data['accounts'])} accounts.")
    if not args.apply:print('Dry-run only. Use --apply --actor-id with AFRIGOALS_DEMO_PASSWORD to save.');return
    if not args.actor_id or not os.environ.get('AFRIGOALS_DEMO_PASSWORD'):parser.error('Administrator actor ID and AFRIGOALS_DEMO_PASSWORD required')
    run_sql(seed_sql(data,args.actor_id,os.environ['AFRIGOALS_DEMO_PASSWORD']))
    with (ROOT/'docs/futsal-demo-accounts.csv').open('w',newline='',encoding='utf-8') as f:
        w=csv.writer(f);w.writerow(['name','email','role']);w.writerows([a['name'],a['email'],a['role']] for a in data['accounts'])
    print('Committed labelled futsal demo records; existing demo records and credentials were preserved.')

if __name__=='__main__':main()
