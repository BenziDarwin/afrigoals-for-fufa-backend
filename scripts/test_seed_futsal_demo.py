import sys
from pathlib import Path
import unittest
sys.path.insert(0,str(Path(__file__).resolve().parent))
from seed_futsal_demo import manifest,seed_sql

class FutsalDemoTests(unittest.TestCase):
    def test_seed_identities_are_stable_and_labelled(self):
        first,second=manifest(),manifest()
        self.assertEqual(first,second)
        self.assertTrue(first['league_name'].startswith('Demo '))
        self.assertEqual(len(first['teams']),4)
        self.assertEqual(len(first['accounts']),7)
        self.assertEqual(len({a['email'] for a in first['accounts']}),7)
        players=[p for t in first['teams'] for p in t['players']]
        self.assertEqual(len(players),40)
        self.assertEqual(len({p['uuid'] for p in players}),40)
        self.assertTrue(all(p['name'].startswith('Demo ') for p in players))

    def test_results_and_events_agree(self):
        d=manifest()
        self.assertEqual(sum(g['home_score'] is not None for g in d['games']),3)
        self.assertEqual(sum(len(g['events']) for g in d['games']),98)
        for g in d['games']:
            for side in ['home','away']:
                goals=[e for e in g['events'] if e['type']=='goal' and e['team_uuid']==g[side+'_uuid']]
                self.assertEqual(len(goals),g[side+'_score'] or 0)
            self.assertTrue(all(0<=e['x']<=100 and 0<=e['y']<=100 for e in g['events']))

    def test_only_matching_team_players_participate(self):
        d=manifest();teams={t['uuid']:{p['uuid'] for p in t['players']} for t in d['teams']}
        for g in d['games']:
            for e in g['events']:
                self.assertIn(e['team_uuid'],[g['home_uuid'],g['away_uuid']])
                self.assertIn(e['player_uuid'],teams[e['team_uuid']])
                if e['secondary_role'] in ['RECEIVER','ASSISTER']:
                    self.assertIn(e['secondary_uuid'],teams[e['team_uuid']])
                else:
                    self.assertNotIn(e['secondary_uuid'],teams[e['team_uuid']])

    def test_apply_is_additive_and_preserves_credentials(self):
        sql=seed_sql(manifest(),13,'testpass123')
        self.assertNotIn('DELETE FROM',sql)
        self.assertNotIn('DROP TABLE',sql)
        self.assertNotIn('UPDATE users',sql)
        self.assertIn('ON CONFLICT DO NOTHING',sql)
        self.assertIn('Demo email conflicts with another account',sql)
        self.assertIn("'IMPORT'",sql)

if __name__=='__main__':unittest.main()
