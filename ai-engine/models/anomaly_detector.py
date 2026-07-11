import numpy as np
import pickle
import os
from sklearn.ensemble import IsolationForest

MODEL_PATH = os.path.join(os.path.dirname(__file__), '..', 'models_pkl', 'anomaly_detector.pkl')

class AnomalyDetector:
    def __init__(self, contamination=0.05, random_state=42):
        self.model = IsolationForest(
            n_estimators=200,
            max_samples='auto',
            contamination=contamination,
            random_state=random_state,
            n_jobs=-1
        )
        self.trained = False
        self.feature_names = None

    def _extract_features(self, data):
        arr = np.array(data)
        features = np.column_stack([
            arr,
            np.gradient(arr, edge_order=1),
            np.convolve(arr, np.ones(6)/6, mode='same'),
            np.abs(arr - np.mean(arr)),
        ])
        self.feature_names = ['value', 'gradient', 'ma_6', 'deviation']
        return np.nan_to_num(features)

    def train(self, data):
        if len(data) < 50:
            return False
        features = self._extract_features(data)
        self.model.fit(features)
        self.trained = True
        os.makedirs(os.path.dirname(MODEL_PATH), exist_ok=True)
        with open(MODEL_PATH, 'wb') as f:
            pickle.dump({'model': self.model, 'feature_names': self.feature_names}, f)
        return True

    def load(self):
        if os.path.exists(MODEL_PATH):
            with open(MODEL_PATH, 'rb') as f:
                data = pickle.load(f)
                self.model = data['model']
                self.feature_names = data.get('feature_names')
                self.trained = True
                return True
        return False

    def predict(self, data):
        if not self.trained:
            return np.zeros(len(data))
        features = self._extract_features(data)
        preds = self.model.predict(features)
        scores = self.model.score_samples(features)
        return np.where(preds == -1, 1, 0), scores

    def detect(self, values):
        if not self.trained and not self.load():
            return []
        arr = np.array(values)
        preds, scores = self.predict(arr)
        results = []
        for i, (val, pred, score) in enumerate(zip(values, preds, scores)):
            if pred == 1:
                severity = 'critical' if score < -0.3 else 'warning' if score < -0.15 else 'info'
                results.append({
                    'index': i,
                    'value': float(val),
                    'anomaly': True,
                    'severity': severity,
                    'anomaly_score': float(score)
                })
        return results

    def get_model_info(self):
        return {
            'trained': self.trained,
            'model_type': 'IsolationForest',
            'n_estimators': 200,
            'features': self.feature_names or ['value', 'gradient', 'ma_6', 'deviation'],
            'model_path': MODEL_PATH if os.path.exists(MODEL_PATH) else None
        }
