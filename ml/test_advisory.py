import unittest
from ml.advisory import (
    detect_multivariate_anomaly,
    forecast_demand,
    detect_sensor_drift,
    assess_leakage_risk,
)


class TestMLAdvisory(unittest.TestCase):
    def test_multivariate_anomaly_flags_outlier_as_advisory(self):
        hist = [[1000, 8000, 900, 10], [1050, 8100, 920, -5], [980, 7950, 890, 15], [1020, 8050, 910, 5]]
        res = detect_multivariate_anomaly(hist, [5000, 8000, 900, 3500])
        self.assertTrue(res.advisory)
        self.assertTrue(res.flagged)

    def test_demand_forecast(self):
        res = forecast_demand([4000, 4200, 4100, 4300], occupancy=30, horizon_days=2)
        self.assertTrue(res.advisory)
        self.assertGreater(res.score, 8000)

    def test_sensor_drift_and_leakage_risk(self):
        drift = detect_sensor_drift([0.01, 0.08, 0.16, 0.25, 0.34])
        self.assertTrue(drift.flagged)
        leak = assess_leakage_risk([450, 520, 480, 510])
        self.assertTrue(leak.flagged)
        self.assertTrue(leak.advisory)


if __name__ == "__main__":
    unittest.main()
