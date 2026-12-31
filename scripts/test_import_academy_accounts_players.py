import copy
import importlib.util
import json
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location('seed', Path(__file__).with_name('import_academy_accounts_players.py'))
seed = importlib.util.module_from_spec(spec)
spec.loader.exec_module(seed)


class AcademySeedTests(unittest.TestCase):
    def setUp(self):
        self.data = json.loads(seed.MANIFEST.read_text(encoding='utf-8'))

    def test_accounts_are_unique_and_normalized(self):
        seed.validate(self.data)
        emails = [seed.account_email(t) for t in self.data['teams']]
        self.assertEqual(len(set(emails)), 20)
        self.assertEqual(seed.account_email("St. Mary's Kitende Soccer Academy"), 'stmaryskitendesocceracademy@gmail.com')

    def test_sources_and_squad_positions_are_preserved(self):
        rays = [p for p in self.data['players'] if p['team'] == 'Rays of Grace Academy']
        self.assertEqual(len(rays), 20)
        self.assertEqual(sum(p['position'] == 'Goalkeeper' for p in rays), 3)
        self.assertTrue(all(p['sources'] for p in self.data['players']))
        self.assertTrue(any(p['position'] == '' for p in self.data['players']))
        self.assertTrue(all('jersey_number' not in p and 'date_of_birth' not in p for p in self.data['players']))

    def test_duplicate_reordered_names_are_rejected(self):
        duplicate = copy.deepcopy(self.data['players'][0])
        duplicate['name'] = ' '.join(reversed(duplicate['name'].split()))
        self.data['players'].append(duplicate)
        with self.assertRaises(ValueError):
            seed.validate(self.data)

    def test_invalid_team_and_missing_source_are_rejected(self):
        self.data['players'][0]['team'] = 'Unrelated senior team'
        with self.assertRaises(ValueError):
            seed.validate(self.data)
        self.data = json.loads(seed.MANIFEST.read_text(encoding='utf-8'))
        self.data['players'][0]['sources'] = []
        with self.assertRaises(ValueError):
            seed.validate(self.data)

    def test_import_preserves_existing_records_and_does_not_infer_lineups(self):
        sql = seed.import_sql(self.data, 13, 'testpass123')
        self.assertIn("crypt(seed_password,gen_salt('bf',10))", sql)
        self.assertNotIn('UPDATE users', sql)
        self.assertNotIn('UPDATE players', sql)
        self.assertNotIn('INSERT INTO formations', sql)
        self.assertNotIn('INSERT INTO lineup_players', sql)
        self.assertIn('Player identity exists in another team', sql)
        self.assertIn('Account email already belongs to another scope', sql)


if __name__ == '__main__':
    unittest.main()
