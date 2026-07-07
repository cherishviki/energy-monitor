 from ..models.recommender import EnergyRecommender
 
 recommender = EnergyRecommender()
 
 def get_recommender() -> EnergyRecommender:
     return recommender
