 from ..models.anomaly_detector import AnomalyDetector
 
 detector = AnomalyDetector()
 
 def get_detector() -> AnomalyDetector:
     return detector
