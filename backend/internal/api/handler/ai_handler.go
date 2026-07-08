package handler

import (
	"database/sql"
	"fmt"
	"math/rand"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/energy-monitor/backend/internal/simulator"
	"github.com/energy-monitor/backend/pkg/response"
)

type AIHandler struct {
	db *sql.DB
}

func NewAIHandler(db *sql.DB) *AIHandler {
	return &AIHandler{db: db}
}

type AIAnomaly struct {
	Type       string `json:"type"`
	Message    string `json:"message"`
	Severity   string `json:"severity"`
	EnergyType string `json:"energy_type"`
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
	{1, "优化高峰用电时段", "建议将高能耗工序调整至平谷时段（23:00-06:00），可降低电费约15-20%", "high", "peak_shaving"},
	{2, "压缩空气系统泄漏排查", "压缩空气系统泄漏通常占产线总能耗的10-30%，建议每月巡检管道", "high", "maintenance"},
	{3, "蒸汽管道保温升级", "蒸汽管道保温老化会导致大量热量损失，建议每季度检查保温层", "medium", "efficiency"},
	{4, "建立能效考核机制", "将能耗指标纳入班组绩效考核，可刺激主动节能行为", "medium", "management"},
	{5, "更换高效电机", "将老旧电机替换为IE4能效电机，可节省电耗5-10%", "high", "efficiency"},
	{6, "余热回收利用", "利用产线余热预热锅炉给水或供暖，可降低天然气消耗", "medium", "efficiency"},
	{7, "照明系统节能改造", "更换LED灯具并加装智能感应控制，预计节省照明电耗", "low", "efficiency"},
	{8, "优化空压机运行台数", "根据用气量动态调整空压机运行台数，减少空载损耗", "medium", "peak_shaving"},
}

func (h *AIHandler) AnomalyCurrent(c *gin.Context) {
	readings := simulator.GetRealtimeReadings()
	simAlerts := simulator.GetActiveAlerts()

	var anomalies []AIAnomaly

	// Check current vs average for anomalies
	for _, r := range readings {
		if r.Avg > 0 && r.Current > r.Avg*1.5 {
			anomalies = append(anomalies, AIAnomaly{
				Type:       "energy_spike",
				Message:    fmt.Sprintf("%s消耗异常偏高（当前 %.1f，正常均值 %.1f）", r.TypeName, r.Current, r.Avg),
				Severity:   "warning",
				EnergyType: r.EnergyType,
				Current:    r.Current,
				Expected:   r.Avg,
			})
		} else if r.Trend == "up" && r.Current > r.Avg*1.2 {
			anomalies = append(anomalies, AIAnomaly{
				Type:       "trend_alert",
				Message:    fmt.Sprintf("%s消耗呈上升趋势（当前 %.1f，较均值上升 %.0f%%）", r.TypeName, r.Current, (r.Current/r.Avg-1)*100),
				Severity:   "info",
				EnergyType: r.EnergyType,
				Current:    r.Current,
				Expected:   r.Avg,
			})
		}
	}

	// Add simulator alerts
	for _, a := range simAlerts {
		anomalies = append(anomalies, AIAnomaly{
			Type:     a.Severity,
			Message:  a.Message,
			Severity: a.Severity,
			Current:  a.Actual,
			Expected: a.Threshold,
		})
	}

	if len(anomalies) == 0 {
		response.Success(c, gin.H{"status": "normal", "message": "当前能耗状态正常，各项指标均在合理范围内", "anomalies": []AIAnomaly{}})
		return
	}

	response.Success(c, gin.H{"status": "alert", "message": fmt.Sprintf("发现 %d 项异常", len(anomalies)), "anomalies": anomalies})
}

func (h *AIHandler) RecommendPlan(c *gin.Context) {
	readings := simulator.GetRealtimeReadings()

	// Analyze which energy type has highest consumption
	var topEnergy string
	var topValue float64
	for _, r := range readings {
		if r.Current > topValue {
			topValue = r.Current
			topEnergy = r.TypeName
		}
	}

	// Generate dynamic recommendations based on current state
	var recs []AIRecommendation
	used := make(map[int]bool)

	if topEnergy != "" {
		recs = append(recs, AIRecommendation{
			Id: 100, Title: fmt.Sprintf("关注 %s 的能耗优化", topEnergy),
			Description: fmt.Sprintf("当前 %s 消耗最高（%.1f %s），建议优先排查该能源类型的主要耗能设备", topEnergy, topValue, readings[0].Unit),
			Impact: "high", Category: "analysis",
		})
	}

	// Add 3-4 random templates
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	indices := rng.Perm(len(recTemplates))
	count := 0
	for _, idx := range indices {
		if count >= 4 {
			break
		}
		if used[recTemplates[idx].Id] {
			continue
		}
		used[recTemplates[idx].Id] = true
		recs = append(recs, recTemplates[idx])
		count++
	}

	response.Success(c, gin.H{"recommendations": recs})
}

func (h *AIHandler) EfficiencyScore(c *gin.Context) {
	if h.db == nil {
		response.Success(c, gin.H{"lines": []AIEfficiency{}})
		return
	}

	readings := simulator.GetRealtimeReadings()
	_ = readings

	// Get production lines and compute efficiency score
	rows, err := h.db.Query("SELECT id, line_name FROM production_lines ORDER BY id")
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	defer rows.Close()

	type lineInfo struct{ id int64; name string }
	var lines []lineInfo
	for rows.Next() {
		var l lineInfo
		rows.Scan(&l.id, &l.name)
		lines = append(lines, l)
	}

	var scores []AIEfficiency
	for _, l := range lines {
		// Simulate efficiency score based on some randomness and line position
		score := 60.0 + float64(l.id)*5.0 + float64(rand.Intn(20))
		if score > 100 {
			score = 100
		}
		grade := "B"
		label := "良好"
		switch {
		case score >= 90:
			grade = "A"
			label = "优秀"
		case score >= 75:
			grade = "B"
			label = "良好"
		case score >= 60:
			grade = "C"
			label = "一般"
		default:
			grade = "D"
			label = "需改进"
		}
		scores = append(scores, AIEfficiency{LineName: l.name, Score: score, Grade: grade, Label: label})
	}

	response.Success(c, gin.H{"lines": scores})
}

func (h *AIHandler) Forecast(c *gin.Context) {
	// Generate a simple forecast for the next 24 hours
	now := time.Now()
	readings := simulator.GetRealtimeReadings()

	type hourlyForecast struct {
		Hour    string  `json:"hour"`
		Value   float64 `json:"value"`
		IsPeak  bool    `json:"is_peak"`
	}

	var forecasts []hourlyForecast

	// If we have readings, use them as base
	if len(readings) > 0 {
		baseValue := readings[0].Current // Use first energy type as example
		for i := 0; i < 24; i++ {
			t := now.Add(time.Duration(i) * time.Hour)
			h := t.Hour()
			var multiplier float64
			switch {
			case h >= 8 && h < 12:
				multiplier = 1.3 + float64(rand.Intn(20))/100.0
			case h >= 13 && h < 17:
				multiplier = 1.2 + float64(rand.Intn(15))/100.0
			case h >= 6 && h < 8:
				multiplier = 0.8 + float64(rand.Intn(15))/100.0
			case h >= 17 && h < 22:
				multiplier = 0.7 + float64(rand.Intn(15))/100.0
			default:
				multiplier = 0.4 + float64(rand.Intn(10))/100.0
			}
			forecasts = append(forecasts, hourlyForecast{
				Hour:   t.Format("15:04"),
				Value:  baseValue * multiplier,
				IsPeak: h >= 8 && h < 12 || h >= 13 && h < 17,
			})
		}
	}

	response.Success(c, gin.H{"forecast": forecasts})
}
