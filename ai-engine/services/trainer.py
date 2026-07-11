import sys, os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))
from models.anomaly_detector import AnomalyDetector
from models.forecaster import EnergyForecaster
from models.efficiency import EfficiencyScorer
import numpy as np
from datetime import datetime, timedelta
import random

def generate_training_data(num_days=90):
    timestamps, values = [], []
    base = datetime.now() - timedelta(days=num_days)
    for i in range(num_days * 24):
        t = base + timedelta(hours=i)
        h = t.hour
        if 6 <= h < 8: mult = 0.8 + random.random() * 0.1
        elif 8 <= h < 12: mult = 1.3 + random.random() * 0.15
        elif 13 <= h < 17: mult = 1.2 + random.random() * 0.1
        elif 17 <= h < 22: mult = 0.7 + random.random() * 0.1
        else: mult = 0.4 + random.random() * 0.1
        if t.weekday() >= 5: mult *= 0.7
        noise = 1.0 + (random.random() - 0.5) * 0.12
        value = 280 * mult * noise * 4
        if random.random() < 0.02: value *= 1.8 + random.random()
        timestamps.append(t)
        values.append(value)
    return timestamps, values

def generate_production_data():
    data = []
    for i in range(4):
        data.append({
            "device_count": 8 - i, "peak_hour_ratio": 0.4 + i * 0.05,
            "night_hour_ratio": 0.15 + i * 0.02, "avg_load": 150 + i * 30,
            "load_variance": 15 + i * 5, "has_maintenance": 1 if i % 2 == 0 else 0,
            "team_experience": 0.4 + i * 0.1, "shift_count": 3 if i < 2 else 2,
            "target_score": 78 - i * 4 + random.uniform(-3, 3),
            "line_name": "line_" + chr(65 + i),
        })
    return data

def train_all():
    detector = AnomalyDetector()
    forecaster = EnergyForecaster()
    scorer = EfficiencyScorer()
    results = {"anomaly": False, "forecast": False, "efficiency": False}
    times, vals = generate_training_data(90)
    print(f"[trainer] generated {len(vals)} training samples")
    results["anomaly"] = detector.train(vals)
    print(f"[trainer] anomaly detector trained: {results['anomaly']}")
    results["forecast"] = forecaster.train(times, vals)
    print(f"[trainer] forecaster trained: {results['forecast']}")
    prod_data = generate_production_data()
    results["efficiency"] = scorer.train(prod_data)
    print(f"[trainer] efficiency scorer trained: {results['efficiency']}")
    return results

if __name__ == "__main__":
    train_all()
