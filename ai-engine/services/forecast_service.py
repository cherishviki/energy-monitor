from models.forecaster import EnergyForecaster
_forecaster = EnergyForecaster()
def get_forecaster():
    return _forecaster
