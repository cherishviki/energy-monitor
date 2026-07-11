package handler

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/energy-monitor/backend/internal/simulator"
	"github.com/energy-monitor/backend/pkg/config"
	"github.com/energy-monitor/backend/pkg/logger"
	"github.com/energy-monitor/backend/pkg/response"
)

type AIHandler struct {
	db          *sql.DB
	aiEngineURL string
	httpClient  *http.Client
}

func NewAIHandler(db *sql.DB, aiCfg *config.AIConfig) *AIHandler {
	url := aiCfg.BaseURL
	if url == "" {
		url = "http://localhost:8000"
	}
	return &AIHandler{db: db, aiEngineURL: url, httpClient: &http.Client{Timeout: 10 * time.Second}}
}

type AIAnomaly struct {
	Type       string  `json:"type"`
	Message    string  `json:"message"`
	Severity   string  `json:"severity"`
	EnergyType string  `json:"energy_type"`
	Current    float64 `json:"current"`
	Expected   float64 `json:"expected"`
}

type AIRecommendation struct {
	Id          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Impact      string `json:"impact"`
	Category    string `json:"category"`
}

type AIEfficiency struct {
	LineName string  `json:"line_name"`
	Score    float64 `json:"score"`
	Grade    string  `json:"grade"`
	Label    string  `json:"label"`
}

type AIForecast struct {
	Hour  string  `json:"hour"`
	Value float64 `json:"value"`
}

var recTemplates = []AIRecommendation{
	{1, "优化高峰用电时段", "建议将高能耗工序调整至平谷时段", "high", "peak_shaving"},
	{2, "压缩空气系统泄漏排查", "压缩空气泄漏通常占产线总能耗10-30%", "high", "maintenance"},
	{3, "蒸汽管道保温升级", "保温老化会导致大量热量损失", "medium", "efficiency"},
	{4, "建立能效考核机制", "将能耗指标纳入班组绩效考核", "medium", "management"},
	{5, "更换高效电机", "替换为IE4能效电机可节省5-10%", "high", "efficiency"},
	{6, "余热回收利用", "回收烟气余热可降低天然气消耗", "medium", "efficiency"},
	{7, "照明系统节能改造", "更换LED灯具并加装智能感应控制", "low", "efficiency"},
	{8, "优化空压机运行台数", "根据用气量动态调整", "medium", "peak_shaving"},
}

func (h *AIHandler) tryPythonEngine(endpoint string, payload io.Reader, result interface{}) bool {
	url := h.aiEngineURL + endpoint
	resp, err := h.httpClient.Post(url, "application/json", payload)
	if err != nil { logger.Warn.Printf("[ai] Python unreachable: %v", err); return false }
	defer resp.Body.Close()
	if resp.StatusCode != 200 { return false }
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil { return false }
	return true
}

func (h *AIHandler) AnomalyCurrent(c *gin.Context) {
	readings := simulator.GetRealtimeReadings()
	simAlerts := simulator.GetActiveAlerts()

	var valsStr string
	typeMap := make(map[string]string)
	for i, r := range readings {
		if i > 0 { valsStr += "," }
		valsStr += fmt.Sprintf("%.2f", r.Current)
		typeMap[fmt.Sprintf("%.2f", r.Current)] = r.TypeName
	}

	if len(valsStr) > 0 {
		url := h.aiEngineURL + "/api/anomaly/detect?values=" + valsStr
		resp, err := h.httpClient.Get(url)
		if err == nil && resp.StatusCode == 200 {
			var pyResult struct {
				Status    string `json:"status"`
				Count     int    `json:"count"`
				Anomalies []struct {
					Index   int     `json:"index"`
					Value   float64 `json:"value"`
					Anomaly bool    `json:"anomaly"`
					Severity string  `json:"severity"`
				} `json:"anomalies"`
			}
			json.NewDecoder(resp.Body).Decode(&pyResult)
			resp.Body.Close()
			var anomalies []AIAnomaly
			for _, a := range pyResult.Anomalies {
				anomalies = append(anomalies, AIAnomaly{
					Type: a.Severity, Severity: a.Severity, Current: a.Value,
					Message: fmt.Sprintf("ML检测异常: 值=%.1f 严重度=%s", a.Value, a.Severity),
				})
			}
			response.Success(c, gin.H{"status": "ml_engine", "anomalies": anomalies, "message": fmt.Sprintf("ML检测: %d项异常", len(anomalies))})
			return
		}
		if resp != nil { resp.Body.Close() }
	}

	var anomalies []AIAnomaly
	for _, r := range readings {
		if r.Avg > 0 && r.Current > r.Avg*1.5 {
			anomalies = append(anomalies, AIAnomaly{Type: "energy_spike",
				Message: fmt.Sprintf("%s消耗异常偏高", r.TypeName), Severity: "warning",
				EnergyType: r.EnergyType, Current: r.Current, Expected: r.Avg})
		} else if r.Trend == "up" && r.Current > r.Avg*1.2 {
			anomalies = append(anomalies, AIAnomaly{Type: "trend_alert",
				Message: fmt.Sprintf("%s消耗上升趋势", r.TypeName), Severity: "info",
				EnergyType: r.EnergyType, Current: r.Current, Expected: r.Avg})
		}
	}
	for _, a := range simAlerts {
		anomalies = append(anomalies, AIAnomaly{Type: a.Severity, Message: a.Message, Severity: a.Severity, Current: a.Actual, Expected: a.Threshold})
	}
	if len(anomalies) == 0 {
		response.Success(c, gin.H{"status": "normal", "message": "当前能耗状态正常", "anomalies": []AIAnomaly{}})
		return
	}
	response.Success(c, gin.H{"status": "fallback_rule", "message": fmt.Sprintf("规则检测: %d项异常", len(anomalies)), "anomalies": anomalies})
}

func (h *AIHandler) RecommendPlan(c *gin.Context) {
	readings := simulator.GetRealtimeReadings()
	var topName string; var topVal float64
	for _, r := range readings {
		if r.Current > topVal { topVal = r.Current; topName = r.TypeName }
	}
	var recs []AIRecommendation
	if topName != "" {
		recs = append(recs, AIRecommendation{Id: 100, Title: fmt.Sprintf("关注%s的能耗优化", topName),
			Description: fmt.Sprintf("当前%s消耗最高(%.1f)", topName, topVal), Impact: "high", Category: "analysis"})
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	indices := rng.Perm(len(recTemplates))
	for i, idx := range indices { if i >= 5 { break }; recs = append(recs, recTemplates[idx]) }
	response.Success(c, gin.H{"status": "ok", "recommendations": recs})
}

func (h *AIHandler) EfficiencyScore(c *gin.Context) {
	if h.db == nil { response.Success(c, gin.H{"lines": []AIEfficiency{}, "status": "no_db"}); return }
	rows, err := h.db.Query("SELECT id, line_name FROM production_lines ORDER BY id")
	if err != nil { response.ServerError(c, err.Error()); return }
	defer rows.Close()
	var lines []struct{id int64; name string}
	for rows.Next() {
		var l struct{id int64; name string}
		rows.Scan(&l.id, &l.name)
		lines = append(lines, l)
	}
	var linesData []map[string]interface{}
	for _, l := range lines {
		did := 8 - int(l.id)
		hasM := 1 - int(l.id) % 2
		linesData = append(linesData, map[string]interface{}{
			"line_name": l.name, "device_count": did,
			"peak_hour_ratio": 0.4+float64(l.id)*0.05, "night_hour_ratio": 0.15+float64(l.id)*0.02,
			"avg_load": 150+float64(l.id)*30, "load_variance": 15+float64(l.id)*5,
			"has_maintenance": hasM, "team_experience": 0.4+float64(l.id)*0.1, "shift_count": 3,
		})
	}
	if len(linesData) > 0 {
		payload, _ := json.Marshal(linesData)
		var pyResult struct {
			Status string        `json:"status"`
			Lines  []AIEfficiency `json:"lines"`
		}
		if h.tryPythonEngine("/api/efficiency/score", bytes.NewReader(payload), &pyResult) {
			response.Success(c, gin.H{"lines": pyResult.Lines, "source": "ml_engine"})
			return
		}
	}
	var scores []AIEfficiency
	for _, l := range lines {
		score := 60.0 + float64(l.id)*5.0 + float64(rand.Intn(20))
		if score > 100 { score = 100 }
		grade, label := "B", "良好"
		if score >= 90 { grade, label = "A", "优秀" } else if score >= 75 { grade, label = "B", "良好" } else if score >= 60 { grade, label = "C", "一般" } else { grade, label = "D", "需改进" }
		scores = append(scores, AIEfficiency{LineName: l.name, Score: score, Grade: grade, Label: label})
	}
	response.Success(c, gin.H{"lines": scores, "source": "fallback_heuristic"})
}

func (h *AIHandler) Forecast(c *gin.Context) {
	readings := simulator.GetRealtimeReadings()
	if len(readings) > 0 {
		var pastVals []float64
		for i := 0; i < 168; i++ {
			t := time.Now().Add(-time.Duration(168-i) * time.Hour)
			hr := t.Hour()
			var m float64
			if hr >= 8 && hr < 12 { m = 1.3 } else if hr >= 13 && hr < 17 { m = 1.2 } else if hr >= 6 && hr < 8 { m = 0.8 } else if hr >= 17 && hr < 22 { m = 0.7 } else { m = 0.4 }
			pastVals = append(pastVals, readings[0].Current*m/1.3)
		}
		payload, _ := json.Marshal(map[string]interface{}{"values": pastVals, "steps": 24})
		var pyResult struct {
			Status     string              `json:"status"`
			Predictions []AIForecast        `json:"predictions"`
			FeatureImp  map[string]float64  `json:"feature_importance"`
		}
		if h.tryPythonEngine("/api/forecast", bytes.NewReader(payload), &pyResult) {
			response.Success(c, gin.H{
				"forecast": pyResult.Predictions,
				"feature_importance": pyResult.FeatureImp,
				"source": "ml_engine",
			})
			return
		}
	}
	var forecasts []AIForecast
	if len(readings) > 0 {
		base := readings[0].Current
		for i := 0; i < 24; i++ {
			t := time.Now().Add(time.Duration(i) * time.Hour)
			hr := t.Hour()
			var m float64
			switch {
			case hr >= 8 && hr < 12: m = 1.3 + float64(rand.Intn(20))/100.0
			case hr >= 13 && hr < 17: m = 1.2 + float64(rand.Intn(15))/100.0
			case hr >= 6 && hr < 8: m = 0.8 + float64(rand.Intn(15))/100.0
			case hr >= 17 && hr < 22: m = 0.7 + float64(rand.Intn(15))/100.0
			default: m = 0.4 + float64(rand.Intn(10))/100.0
			}
			forecasts = append(forecasts, AIForecast{Hour: t.Format("15:04"), Value: base * m})
		}
	}
	response.Success(c, gin.H{"forecast": forecasts, "source": "fallback_rule"})
}