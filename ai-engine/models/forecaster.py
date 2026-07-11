import numpy as np
import pickle
import os
from sklearn.ensemble import RandomForestRegressor
from sklearn.preprocessing import StandardScaler

MODEL_PATH = os.path.join(os.path.dirname(__file__), '..', 'models_pkl', 'forecaster.pkl')

class EnergyForecaster:
    def __init__(self, random_state=42):
        self.model = RandomForestRegressor(
            n_estimators=150,
            max_depth=15,
            min_samples_leaf=4,
            random_state=random_state,
            n_jobs=-1
        )
        self.scaler = StandardScaler()
        self.trained = False

    def _build_features(self, timestamps, values):
        features = []
        for ts in timestamps:
            hour = ts.hour
            day = ts.weekday()
            features.append([
                hour,
                day,
                1 if day >= 5 else 0,
                1 if 8 <= hour < 12 or 13 <= hour < 17 else 0,
                np.sin(2 * np.pi * hour / 24),
                np.cos(2 * np.pi * hour / 24),
                1 if hour < 8 else (2 if hour < 12 else (3 if hour < 17 else (4 if hour < 22 else 5))),
            ])
        features = np.array(features)
        if values is not None:
            vals = np.array(values)
            vals = np.nan_to_num(vals)
            for i in range(1, 7):
                shifted = np.roll(vals, i)
                shifted[:i] = vals[0]
                features = np.column_stack([features, shifted])
            ma_3 = np.convolve(vals, np.ones(3)/3, mode='same')
            ma_6 = np.convolve(vals, np.ones(6)/6, mode='same')
            features = np.column_stack([features, ma_3, ma_6])
        return np.nan_to_num(features)

    def train(self, timestamps, values):
        if len(values) < 100:
            return False
        X = self._build_features(timestamps, values)
        y = np.array(values)
        X_scaled = self.scaler.fit_transform(X)
        self.model.fit(X_scaled, y)
        self.trained = True
        os.makedirs(os.path.dirname(MODEL_PATH), exist_ok=True)
        with open(MODEL_PATH, 'wb') as f:
            pickle.dump({'model': self.model, 'scaler': self.scaler}, f)
        return True

    def load(self):
        if os.path.exists(MODEL_PATH):
            with open(MODEL_PATH, 'rb') as f:
                data = pickle.load(f)
                self.model = data['model']
                self.scaler = data['scaler']
                self.trained = True
                return True
        return False

    def forecast(self, past_timestamps, past_values, future_steps=24):
        if not self.trained and not self.load():
            return None
        last_time = past_timestamps[-1] if past_timestamps else None
        if last_time is None:
            return None
        future_timestamps = [type(last_time)(last_time.year, last_time.month, last_time.day,
                                              (last_time.hour + i) % 24,
                                              last_time.minute, last_time.second)
                             for i in range(1, future_steps + 1)]
        last_values = list(past_values)
        predictions = []
        for ts in future_timestamps:
            feat = self._build_features([ts], last_values[-168:] if len(last_values) > 168 else last_values)
            X_scaled = self.scaler.transform(feat)
            pred = self.model.predict(X_scaled)[0]
            predictions.append(float(max(pred, 0)))
            last_values.append(predictions[-1])
        return predictions, future_timestamps

    def feature_importance(self):
        if not self.trained:
            return {}
        names = ['hour', 'day_of_week', 'is_weekend', 'is_peak', 'sin_hour', 'cos_hour', 'period']
        names += [f'lag_{i}' for i in range(1, 7)] + ['ma_3', 'ma_6']
        importances = self.model.feature_importances_
        top_idx = np.argsort(importances)[-8:]
        return {names[i]: float(importances[i]) for i in top_idx}

    def get_model_info(self):
        return {
            'trained': self.trained,
            'model_type': 'RandomForestRegressor',
            'n_estimators': 150,
            'max_depth': 15,
            'features': 16,
            'model_path': MODEL_PATH if os.path.exists(MODEL_PATH) else None
        }
