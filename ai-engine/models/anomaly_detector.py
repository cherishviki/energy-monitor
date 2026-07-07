 import numpy as np
 from sklearn.ensemble import IsolationForest
 
 class AnomalyDetector:
     def __init__(self, contamination=0.05):
         self.model = IsolationForest(contamination=contamination, random_state=42)
         self.trained = False
 
     def train(self, data: np.ndarray):
         self.model.fit(data.reshape(-1, 1))
         self.trained = True
 
     def predict(self, data: np.ndarray):
         if not self.trained:
             return np.zeros_like(data)
         preds = self.model.predict(data.reshape(-1, 1))
         return np.where(preds == -1, 1, 0)
 
     def detect(self, values: list[float]) -> list[dict]:
         arr = np.array(values)
         preds = self.predict(arr)
         results = []
         for i, (val, pred) in enumerate(zip(values, preds)):
             if pred == 1:
                 results.append({"index": i, "value": val, "anomaly": True})
         return results
