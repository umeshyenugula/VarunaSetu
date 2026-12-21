"""Unit tests for VarunaSetu v2 Plane B mathematical engines."""
import unittest
from v2.ablation import ABLATION_BENCHMARKS, run_v2_pipeline
from v2.safety_kernel import hodge_decompose_transfers


class TestVarunaSetuV2PlaneB(unittest.TestCase):
    def test_end_to_end_certificates_and_invariants(self):
        out = run_v2_pipeline(rain_mm=24.5, sybil_boost_mm=45.0)
        self.assertTrue(out["mass_balance"]["continuity_certified"])
        self.assertLessEqual(out["mass_balance"]["max_abs_residual"], 1e-5)
        self.assertIn("8960b10c107ffff", out["sheaf_coboundary"]["flagged_nodes"])
        self.assertEqual(out["conformal_audit"]["verdict"], "REJECT")
        self.assertTrue(out["hodge_cycle"]["wash_trading_flagged"])
        self.assertLessEqual(out["hodge_cycle"]["orthogonality_residual"], 1e-10)
        self.assertTrue(out["dispatch_opt"]["safety_certified"])
        self.assertEqual(len(ABLATION_BENCHMARKS), 7)

    def test_acyclic_hodge_has_zero_cycle_fraud(self):
        res = hodge_decompose_transfers(["A", "B", "C"], [("A", "B"), ("B", "C")], [100.0, 100.0])
        self.assertLess(res["circularity_fraud_ratio"], 1e-6)
        self.assertFalse(res["wash_trading_flagged"])


if __name__ == "__main__":
    unittest.main()
