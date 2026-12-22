import unittest
from operaciones import expiry_state,promotion_ready,prevention_check,closure_gate,find_skills_radar
class T(unittest.TestCase):
 def test_expiry(self):
  self.assertEqual(expiry_state({"expires":"2026-12-01","days_in_observation":0}),"observar")
  self.assertEqual(expiry_state({"expires":"2026-12-01","days_in_observation":8}),"papelera")
  self.assertEqual(expiry_state({"expires":"2026-12-01","days_in_observation":15}),"borrar_con_confirmacion")
  self.assertEqual(expiry_state({"expires":"2027-01-01"}),"vigente")
 def test_promotion(self):
  self.assertTrue(promotion_ready({"good_uses":5,"verified_improvements":2}))
  self.assertFalse(promotion_ready({"good_uses":4,"verified_improvements":2}))
  self.assertFalse(promotion_ready({"good_uses":9,"verified_improvements":3,"quarantined":True}))
 def test_prevention(self):
  self.assertTrue(prevention_check({"risks":["repetir error"],"evidence_plan":"hash"})["ok"])
  self.assertFalse(prevention_check({"external_effect":True})["ok"])
 def test_closure(self):
  self.assertTrue(closure_gate({"outcome":"ok","evidence":"hash","verification":"releido","next_step":"ninguno","prevention_outcome":"prevenido"})["ok"])
  self.assertFalse(closure_gate({"claimed_complete":True,"outcome":"ok"})["ok"])
 def test_radar(self):
  r=find_skills_radar("pdf tools","search");self.assertTrue(r["ok"]);self.assertEqual(r["env"]["DISABLE_TELEMETRY"],"1")
  self.assertFalse(find_skills_radar("x","add")["ok"])
if __name__=="__main__": unittest.main()
