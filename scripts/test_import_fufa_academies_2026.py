import copy
import importlib.util
import json
from pathlib import Path
import unittest
module_path=Path(__file__).with_name('import_fufa_academies_2026.py')
spec=importlib.util.spec_from_file_location('academy_import',module_path)
module=importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
class HistoricalImportValidation(unittest.TestCase):
 def setUp(self):
  self.data=json.loads(module.MANIFEST.read_text(encoding='utf-8'))
 def test_verified_manifest(self):
  module.validate(self.data)
  self.assertEqual(len(self.data['teams']),20)
  self.assertEqual(len(self.data['matches']),26)
  self.assertEqual(sum(m['home_score'] is not None for m in self.data['matches']),16)
 def test_duplicate_fixture_rejected(self):
  self.data['matches'].append(copy.deepcopy(self.data['matches'][0]))
  with self.assertRaises(ValueError):module.validate(self.data)
 def test_partial_score_rejected(self):
  self.data['matches'][0]['away_score']=None
  with self.assertRaises(ValueError):module.validate(self.data)
 def test_cross_group_rejected(self):
  self.data['matches'][0]['group']='Buganda'
  with self.assertRaises(ValueError):module.validate(self.data)
 def test_missing_source_rejected(self):
  self.data['matches'][0]['source']='unknown'
  with self.assertRaises(ValueError):module.validate(self.data)
 def test_negative_score_rejected(self):
  self.data['matches'][0]['home_score']=-1
  with self.assertRaises(ValueError):module.validate(self.data)
if __name__=='__main__':unittest.main()
