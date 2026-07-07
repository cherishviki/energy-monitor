 class EnergyRecommender:
     def __init__(self):
         self.cases = [
             {"title": "变频器改造", "saving": 0.15, "payback_years": 2.5, "description": "对电机加装变频器，根据负载自动调节转速"},
             {"title": "LED照明替换", "saving": 0.08, "payback_years": 1.5, "description": "将传统照明替换为LED灯具"},
             {"title": "余热回收", "saving": 0.12, "payback_years": 3.0, "description": "回收烟气余热用于预热原料"},
         ]
 
     def recommend(self, context: dict) -> list[dict]:
         return self.cases
