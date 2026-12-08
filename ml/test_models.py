import unittest
from ml.models import (
    MODEL_REGISTRY,
    assess_sensor_health_ml,
    detect_leakage_anomaly,
    detect_water_quality_anomaly,
    evaluate_classification,
    evaluate_regression_split,
    forecast_demand_horizons,
    forecast_groundwater_trend,
    forecast_rainfall_horizons,
    predict_rooftop_harvesting,
    predict_shortage,
)


class TestMLModelsSuite(unittest.TestCase):
    def test_registry_has_9_advisory_models(self):
        self.assertEqual(len(MODEL_REGISTRY), 9)
        self.assertTrue(all(m.advisory_only for m in MODEL_REGISTRY))

    def test_rainfall_and_demand_horizons_and_missing_data(self):
        short_rain = forecast_rainfall_horizons([1.0, 2.0])
        self.assertEqual(short_rain[0].status, "INSUFFICIENT_DATA")
        self.assertIsNone(short_rain[0].value)

        full_rain = forecast_rainfall_horizons([2.0, 4.0, 6.0, 8.0, 10.0, 12.0, 8.0, 6.0, 4.0, 2.0, 1.0, 0.5])
        self.assertEqual(len(full_rain), 5)
        self.assertEqual(full_rain[0].data_class, "FORECAST")

        dem = forecast_demand_horizons([4000, 4200, 4100, 4300, 4150])
        self.assertIn("daily", dem)
        self.assertIn("weekly", dem)
        self.assertGreater(dem["weekly"].value, dem["daily"].value)

    def test_regression_and_classification_evaluation(self):
        reg = evaluate_regression_split([100, 105, 110, 108, 112, 115, 113, 118])
        self.assertGreater(reg["samples"], 0)
        self.assertGreaterEqual(reg["mae"], 0.0)

        cls = evaluate_classification([True, False, True, False], [True, False, False, False])
        self.assertEqual(cls["tp"], 1)
        self.assertEqual(cls["fn"], 1)

    def test_anomaly_sensor_quality_shortage_rwh_gw(self):
        hist = [[1000, 8000, 900, 5], [1020, 8100, 910, 10], [990, 7950, 895, 0], [1010, 8050, 905, 5]]
        anom = detect_leakage_anomaly(hist, [5000, 8000, 900, 3200])
        self.assertTrue(anom.flagged)
        self.assertTrue(anom.advisory_only)

        sh = assess_sensor_health_ml([500.0, 500.0, 500.0, 500.0])
        self.assertTrue(sh.flagged)

        wq = detect_water_quality_anomaly(4.5, 900, 12.0, 1200, 25.0)
        self.assertTrue(wq.flagged)
        self.assertIn("cannot certify potability", wq.explanation)

        shortage = predict_shortage(5000, 1000, 1500, 0)
        self.assertTrue(shortage.flagged)

        rwh = predict_rooftop_harvesting(20, 400, 0.85, observed_rwh_l=1000)
        self.assertTrue(rwh.flagged)

        gw_short = forecast_groundwater_trend([12.0, 12.2, 12.4])
        self.assertEqual(gw_short.status, "INSUFFICIENT_DATA")
        gw_ok = forecast_groundwater_trend([12.0, 12.2, 12.4, 12.6, 12.9, 13.1])
        self.assertEqual(gw_ok.data_class, "FORECAST")


if __name__ == "__main__":
    unittest.main()
