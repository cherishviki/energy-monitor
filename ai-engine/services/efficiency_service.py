from models.efficiency import EfficiencyScorer
_scorer = EfficiencyScorer()
def get_scorer():
    return _scorer
