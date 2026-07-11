import numpy as np
import pickle
import os
from sklearn.ensemble import GradientBoostingRegressor
from sklearn.preprocessing import StandardScaler

MODEL_PATH = os.path.join(os.path.dirname(__file__), '..', 'models_pkl', 'efficiency.pkl')

class EfficiencyScorer:
    def __init__(self, random_state=42):
        self.model = GradientBoostingRegressor(
            n_estimators=200,
            max_depth=4,
            learning_rate=0.08,
            loss='huber',
            random_state=random_state
        )
        self.scaler = StandardScaler()
        self.trained = False

    def train(self, production_data):
        if len(production_data) < 4:
            return False
        X = []
        y = []
        for row in production_data:
            X.append([
                row.get('device_count', 1),
                row.get('peak_hour_ratio', 0.5),
                row.get('night_hour_ratio', 0.2),
                row.get('avg_load', 100),
                row.get('load_variance', 20),
                row.get('has_maintenance', 0),
                row.get('team_experience', 0.5),
                row.get('shift_count', 3),
            ])
            y.append(row.get('target_score', 75))
        X = np.array(X)
        y = np.array(y)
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

    def score(self, line_data):
        if not self.trained and not self.load():
            return self._fallback_score(line_data)
        X = [[
            line_data.get('device_count', 1),
            line_data.get('peak_hour_ratio', 0.5),
            line_data.get('night_hour_ratio', 0.2),
            line_data.get('avg_load', 100),
            line_data.get('load_variance', 20),
            line_data.get('has_maintenance', 0),
            line_data.get('team_experience', 0.5),
            line_data.get('shift_count', 3),
        ]]
        X_scaled = self.scaler.transform(np.array(X))
        score = float(self.model.predict(X_scaled)[0])
        score = max(0, min(100, score))
        return self._to_grade(score), score

    def score_multi(self, lines_data):
        results = []
        for ld in lines_data:
            grade, score = self.score(ld)
            results.append({
                'line_name': ld.get('line_name', 'Unknown'),
                'score': round(score, 1),
                'grade': grade,
                'label': self._label(grade)
            })
        return results

    def _to_grade(self, score):
        if score >= 90: return 'A'
        if score >= 75: return 'B'
        if score >= 60: return 'C'
        return 'D'

    def _label(self, grade):
        return {'A': '优秀', 'B': '良好', 'C': '一般', 'D': '需改进'}.get(grade, '未知')

    def _fallback_score(self, ld):
        score = 60.0 + ld.get('device_count', 1) * 3.0
        if ld.get('peak_hour_ratio', 0.5) > 0.6:
            score -= 5
        if ld.get('avg_load', 100) > 200:
            score -= 8
        if ld.get('has_maintenance', 0):
            score += 10
        score = max(0, min(100, score + np.random.uniform(-5, 5)))
        return self._to_grade(score), round(score, 1)

    def feature_importance(self):
        if not self.trained:
            return {}
        names = ['device_count', 'peak_hour_ratio', 'night_hour_ratio', 'avg_load',
                 'load_variance', 'has_maintenance', 'team_experience', 'shift_count']
        importances = self.model.feature_importances_
        top_idx = np.argsort(importances)[::-1]
        return {names[i]: float(importances[i]) for i in top_idx}

    def get_model_info(self):
        return {
            'trained': self.trained,
            'model_type': 'GradientBoostingRegressor',
            'n_estimators': 200,
            'max_depth': 4,
            'features': 8,
            'model_path': MODEL_PATH if os.path.exists(MODEL_PATH) else None
        }
