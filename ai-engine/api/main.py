from fastapi import FastAPI, Query, HTTPException
from fastapi.middleware.cors import CORSMiddleware
import httpx, numpy as np, sys, os, json, math, random
from datetime import datetime, timedelta

sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))
from models.anomaly_detector import AnomalyDetector
from models.forecaster import EnergyForecaster
from models.efficiency import EfficiencyScorer
from services import trainer

app = FastAPI(title="Energy Monitor AI Engine", version="2.0.0")
app.add_middleware(CORSMiddleware, allow_origins=["*"], allow_methods=["*"], allow_headers=["*"])

detector = AnomalyDetector()
forecaster = EnergyForecaster()
scorer = EfficiencyScorer()

@app.on_event("startup")
async def startup():
    trained = False
    if detector.load():
        trained = True
        print("[AI] loaded anomaly detector from disk")
    if forecaster.load():
        trained = True
        print("[AI] loaded forecaster from disk")
    if scorer.load():
        trained = True
        print("[AI] loaded efficiency scorer from disk")
    if not trained:
        print("[AI] no saved models found, running initial training...")
        try:
            trainer.train_all()
        except Exception as e:
            print(f"[AI] training failed: {e}")

@app.get("/health")
def health():
    return {
        "status": "ok", "service": "ai-engine", "version": "2.0.0",
        "anomaly_ready": detector.trained,
        "forecast_ready": forecaster.trained,
        "efficiency_ready": scorer.trained,
    }

@app.get("/api/anomaly/detect")
def detect_anomaly(values: str = Query(..., description="comma-separated float values")):
    try:
        vals = [float(v) for v in values.split(",") if v.strip()]
    except:
        raise HTTPException(400, "invalid values")
    if not detector.trained:
        detector.load()
    results = detector.detect(vals)
    return {"status": "ok", "count": len(results), "anomalies": results[:20]}

@app.get("/api/anomaly/info")
def anomaly_info():
    return detector.get_model_info()

@app.post("/api/forecast")
def forecast_endpoint(body: dict):
    past_values = body.get("values", [])
    steps = body.get("steps", 24)
    if len(past_values) < 24:
        raise HTTPException(400, "need at least 24 past values")
    if not forecaster.trained:
        forecaster.load()
    now = datetime.now()
    past_times = [now - timedelta(hours=len(past_values)-i) for i in range(len(past_values))]
    result = forecaster.forecast(past_times, past_values, steps)
    if result is None:
        raise HTTPException(503, "forecasting model not available")
    predictions, future_times = result
    importances = forecaster.feature_importance()
    return {
        "status": "ok",
        "predictions": [{"timestamp": t.strftime("%m-%d %H:%M"), "value": round(v, 1)}
                        for t, v in zip(future_times, predictions)],
        "feature_importance": importances,
    }

@app.get("/api/forecast/info")
def forecast_info():
    return forecaster.get_model_info()

@app.post("/api/efficiency/score")
def efficiency_score(lines: list[dict]):
    results = scorer.score_multi(lines)
    return {"status": "ok", "lines": results}

@app.get("/api/efficiency/info")
def efficiency_info():
    return scorer.get_model_info()

@app.post("/api/train")
def train_now():
    try:
        result = trainer.train_all()
        detector.load()
        forecaster.load()
        scorer.load()
        return {"status": "ok", "trained": result}
    except Exception as e:
        raise HTTPException(500, f"training failed: {e}")

@app.get("/api/recommend/plan")
def recommend_plan():
    recs = [
        {"id": 1, "title": "????????", "description": "??????????????23:00-06:00?", "impact": "high", "category": "scheduling"},
        {"id": 2, "title": "??????????", "description": "???????????????10-30%", "impact": "high", "category": "maintenance"},
        {"id": 3, "title": "????????", "description": "?????????????", "impact": "medium", "category": "efficiency"},
        {"id": 4, "title": "??????", "description": "???IE4?????????5-10%", "impact": "high", "category": "efficiency"},
        {"id": 5, "title": "??????", "description": "??????????????", "impact": "medium", "category": "efficiency"},
        {"id": 6, "title": "????????", "description": "??LED???????????", "impact": "low", "category": "efficiency"},
    ]
    return {"status": "ok", "recommendations": recs}

@app.post("/api/schedule/optimize")
def optimize_schedule(constraints: dict):
    return {"status": "ok", "message": "Schedule optimization requires production plan data", "suggested_schedule": []}

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)
