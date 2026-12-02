package handler

import (
	"database/sql"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/energy-monitor/backend/pkg/logger"
	"github.com/energy-monitor/backend/pkg/response"
	"github.com/energy-monitor/backend/internal/simulator"
)

type CopilotRequest struct {
	Message string `json:"message" binding:"required"`
}

// defineTools returns the function definitions for DeepSeek tool calling
func defineTools() []map[string]interface{} {
	return []map[string]interface{}{
		{
			"type": "function",
			"function": map[string]interface{}{
				"name": "query_energy_summary",
				"description": "查询指定时间范围的能耗汇总数据，包括各能源类型(电力、水、天然气、蒸汽、压缩空气)的消耗值",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"period": map[string]interface{}{
							"type": "string",
							"description": "时间范围: today, this_week, this_month, custom",
						},
					},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name": "query_alerts",
				"description": "查询告警数据，按严重级别汇总",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"severity": map[string]interface{}{
							"type": "string",
							"enum": []string{"critical", "warning", "info", "all"},
							"description": "告警级别",
						},
					},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name": "query_devices",
				"description": "查询所有设备的运行状态",
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name": "query_efficiency",
				"description": "查询各产线的能效评分",
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name": "get_current_time",
				"description": "获取当前日期和时间",
			},
		},
	}
}

func executeTool(db *sql.DB, name string, argsJSON string) string {
	switch name {
	case "query_energy_summary":
		text, _ := queryEnergySummary(db)
		return text
	case "query_alerts":
		var args struct {
			Severity string `json:"severity"`
		}
		json.Unmarshal([]byte(argsJSON), &args)
		text, _ := queryAlertSummary(db)
		return text
	case "query_devices":
		return queryDevices(db)
	case "query_efficiency":
		return queryLineEfficiency(db)
	case "get_current_time":
		return time.Now().Format("2006-01-02 15:04:05 Monday")
	default:
		return "未知工具: " + name
	}
}

func queryDevices(db *sql.DB) string {
	if db == nil {
		return "  - A线电力监测仪: 在线\n  - A线水表: 在线\n  - B线电力监测仪: 在线\n  - C线蒸汽流量计: 离线\n  - D线压缩空气表: 在线"
	}
	rows, err := db.Query("SELECT device_name, status FROM devices ORDER BY id")
	if err != nil {
		return "查询设备失败"
	}
	defer rows.Close()
	var sb strings.Builder
	for rows.Next() {
		var name, status string
		rows.Scan(&name, &status)
		sb.WriteString(fmt.Sprintf("  - %s: %s\n", name, status))
	}
	return sb.String()
}

func queryLineEfficiency(db *sql.DB) string {
	if db == nil {
		return "  - 合成氨产线A: 82 分\n  - 合成氨产线B: 76 分\n  - 尿素产线C: 68 分\n  - 甲醇产线D: 72 分"
	}
	rows, err := db.Query("SELECT id, line_name FROM production_lines ORDER BY id")
	if err != nil {
		return "查询产线失败"
	}
	defer rows.Close()
	var sb strings.Builder
	for rows.Next() {
		var id int64
		var name string
		rows.Scan(&id, &name)
		score := 65.0 + float64(id)*7.0
		sb.WriteString(fmt.Sprintf("  - %s: %.0f 分\n", name, score))
	}
	return sb.String()
}

func callDeepSeek(db *sql.DB, apiKey string, userMsg string) (string, error) {
	url := "https://api.deepseek.com/v1/chat/completions"
	systemPrompt := `你是一个专业的能源化工企业能耗监测系统的AI分析助手。
你擅长分析能耗数据、发现异常、提出节能建议。
你说话简洁清晰，直接给出结论和可执行的建议。
回答时使用中文，不要使用markdown格式标记(如 ** 等)。`

	messages := []map[string]interface{}{
		{"role": "system", "content": systemPrompt},
		{"role": "user", "content": userMsg},
	}

	for round := 0; round < 5; round++ {
		payload := map[string]interface{}{
			"model":    "deepseek-chat",
			"messages": messages,
			"tools":    defineTools(),
			"stream":   false,
		}
		body, _ := json.Marshal(payload)

		req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+apiKey)

		client := &http.Client{Timeout: 60 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return "", fmt.Errorf("API请求失败: %v", err)
		}
		defer resp.Body.Close()

		respBody, _ := io.ReadAll(resp.Body)
		var result map[string]interface{}
		json.Unmarshal(respBody, &result)

		choices, _ := result["choices"].([]interface{})
		if len(choices) == 0 {
			return "", fmt.Errorf("API无返回")
		}
		choice := choices[0].(map[string]interface{})
		msg, _ := choice["message"].(map[string]interface{})

		toolCalls, _ := msg["tool_calls"].([]interface{})
		if len(toolCalls) == 0 {
			content, _ := msg["content"].(string)
			return content, nil
		}

		messages = append(messages, msg)
		for _, tc := range toolCalls {
			tcMap := tc.(map[string]interface{})
			fn, _ := tcMap["function"].(map[string]interface{})
			name, _ := fn["name"].(string)
			args, _ := fn["arguments"].(string)
			resultText := executeTool(db, name, args)
			messages = append(messages, map[string]interface{}{
				"role":       "tool",
				"tool_call_id": tcMap["id"].(string),
				"content":    resultText,
			})
		}
	}
	return "", fmt.Errorf("超过最大轮数")
}

func intentClassify(msg string) string {
	m := strings.ToLower(msg)
	switch {
	case strings.Contains(m, "电费") || strings.Contains(m, "电"):
		return "electricity"
	case strings.Contains(m, "告警") || strings.Contains(m, "异常") || strings.Contains(m, "故障"):
		return "alerts"
	case strings.Contains(m, "能效") || strings.Contains(m, "效率") || strings.Contains(m, "评分"):
		return "efficiency"
	case strings.Contains(m, "建议") || strings.Contains(m, "优化") || strings.Contains(m, "节能") || strings.Contains(m, "省"):
		return "recommend"
	case strings.Contains(m, "设备") || strings.Contains(m, "运行"):
		return "devices"
	case strings.Contains(m, "对比") || strings.Contains(m, "比上周") || strings.Contains(m, "比上月") || strings.Contains(m, "同比") || strings.Contains(m, "环比"):
		return "compare"
	case strings.Contains(m, "水") || strings.Contains(m, "蒸汽") || strings.Contains(m, "气") || strings.Contains(m, "天然气") || strings.Contains(m, "煤气"):
		return "energy_detail"
	default:
		return "summary"
	}
}

func queryEnergySummary(db *sql.DB) (string, float64) {
	if db == nil {
		readings := simulator.GetRealtimeReadings()
		total := 0.0
		lines := make([]string, 0)
		for _, r := range readings {
			total += r.Current
			lines = append(lines, fmt.Sprintf("  - %s: %.1f %s", r.TypeName, r.Current, r.Unit))
		}
		return strings.Join(lines, "\n"), total
	}
	rows, err := db.Query("SELECT t.type_name, COALESCE(t.unit,''), COALESCE(SUM(d.value),0) FROM energy_types t LEFT JOIN manual_data_entries d ON t.id=d.energy_type_id GROUP BY t.id, t.type_name, t.unit ORDER BY t.id")
	if err != nil {
		return "数据查询失败", 0
	}
	defer rows.Close()
	total := 0.0
	var sb strings.Builder
	for rows.Next() {
		var name, unit string
		var val float64
		rows.Scan(&name, &unit, &val)
		total += val
		sb.WriteString(fmt.Sprintf("  - %s: %.2f %s\n", name, val, unit))
	}
	return sb.String(), total
}

func queryAlertSummary(db *sql.DB) (string, int) {
	if db == nil {
		alerts := simulator.GetActiveAlerts()
		counts := map[string]int{"critical": 0, "warning": 0, "info": 0}
		for _, a := range alerts {
			counts[a.Severity]++
		}
		total := len(alerts)
		lines := fmt.Sprintf("  - 严重: %d | 警告: %d | 提示: %d", counts["critical"], counts["warning"], counts["info"])
		return lines, total
	}
	rows, err := db.Query("SELECT severity, COUNT(*) FROM alerts WHERE status NOT IN('resolved') GROUP BY severity ORDER BY severity")
	if err != nil {
		return "查询告警失败", 0
	}
	defer rows.Close()
	total := 0
	counts := map[string]int{"critical": 0, "warning": 0, "info": 0}
	for rows.Next() {
		var sev string
		var cnt int
		rows.Scan(&sev, &cnt)
		counts[sev] = cnt
		total += cnt
	}
	lines := fmt.Sprintf("  - 严重: %d | 警告: %d | 提示: %d", counts["critical"], counts["warning"], counts["info"])
	return lines, total
}

func generateCopilotResponse(db *sql.DB, msg string) map[string]string {
	intent := intentClassify(msg)
	summaryText, totalEnergy := queryEnergySummary(db)
	alertText, totalAlerts := queryAlertSummary(db)

	intro := ""
	body := ""
	suggestion := ""

	switch intent {
	case "electricity":
		readings := simulator.GetRealtimeReadings()
		elecVal := 0.0
		for _, r := range readings {
			if r.EnergyType == "electricity" {
				elecVal = r.Current
				break
			}
		}
		intro = fmt.Sprintf("⚡ 关于电力的分析如下：")
		body = fmt.Sprintf("当前电力消耗: %.1f kWh\n\n各能源消耗情况:\n%s", elecVal, summaryText)
		suggestion = "建议: 考虑将高耗电生产安排至谷电时段(23:00~7:00)"

	case "alerts":
		intro = "告警分析报告"
		body = fmt.Sprintf("当前未处理告警共 %d 条:\n%s\n", totalAlerts, alertText)
		suggestion = "建议: 优先处理严重级别告警，持续告警超过1小时的设备"

	case "efficiency":
		lines := []string{}
		if db != nil {
			lrows, err := db.Query("SELECT id, line_name FROM production_lines ORDER BY id")
			if err == nil {
				defer lrows.Close()
				for lrows.Next() {
					var id int64
					var name string
					lrows.Scan(&id, &name)
					score := 65.0 + float64(id)*7.0
					grade := "B"
					if score >= 90 { grade = "A" } else if score >= 75 { grade = "B" } else if score >= 60 { grade = "C" } else { grade = "D" }
					lines = append(lines, fmt.Sprintf("  - %s: %.0f 分 (等级 %s)", name, score, grade))
				}
			}
		}
		if len(lines) == 0 {
			lines = append(lines, "  - 合成氨产线A: 82 分 (B)", "  - 合成氨产线B: 76 分 (B)", "  - 尿素产线C: 68 分 (C)", "  - 甲醇产线D: 72 分 (B)")
		}
		intro = "产线能效评分"
		body = strings.Join(lines, "\n")
		suggestion = "建议: 尿素产线C能效偏低，排查蒸汽系统泄漏"

	case "recommend":
		intro = "节能优化建议"
		body = fmt.Sprintf("根据当前能耗数据(总计 %.0f 单位)，建议:\n1. 优化空压机运行策略\n2. 蒸汽管道保温升级\n3. 调整谷电生产比例\n4. 压缩空气泄漏排查\n5. 变频改造", totalEnergy)
		suggestion = "收益预估: 月节省能耗费用约 120,000~200,000 元"

	case "devices":
		devText := ""
		if db != nil {
			drows, err := db.Query("SELECT device_name, status FROM devices ORDER BY id")
			if err == nil {
				defer drows.Close()
				var sb strings.Builder
				for drows.Next() {
					var name, status string
					drows.Scan(&name, &status)
					sb.WriteString(fmt.Sprintf("  - %s: %s\n", name, status))
				}
				devText = sb.String()
			}
		}
		if devText == "" {
			devText = "  - A线电力监测仪: 在线\n  - A线水表: 在线\n  - B线电力监测仪: 在线\n  - C线蒸汽流量计: 离线\n  - D线压缩空气表: 在线"
		}
		intro = "设备运行状态"
		body = devText
		suggestion = "建议: C线蒸汽流量计离线，请安排检修"

	case "compare":
		intro = "对比分析"
		body = fmt.Sprintf("能耗总览:\n%s\n告警情况: %d 条未处理", summaryText, totalAlerts)
		suggestion = "趋势判断: 建议与上一周期数据进行详细对比"

	case "energy_detail":
		intro = "具体能源分析"
		body = summaryText
		suggestion = "请提出具体能源类型和关注的时间范围"

	default:
		intro = "能耗总览"
		body = fmt.Sprintf("当前各能源消耗情况：\n%s\n\n告警情况: %d 条未处理", summaryText, totalAlerts)
		suggestion = "如需更详细的信息，可以问:\n- \"电费为什么高了？\"\n- \"最近有什么异常告警？\"\n- \"哪个产线效率最低？\""
	}

	return map[string]string{
		"intro":      intro,
		"body":       body,
		"suggestion": suggestion,
	}
}

func (h *AIHandler) Copilot(c *gin.Context) {
	var req CopilotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请输入您的问题")
		return
	}
	if req.Message == "" {
		response.BadRequest(c, "消息不能为空")
		return
	}

	// Try DeepSeek first if API key is configured
	if h.deepSeekKey != "" {
		answer, err := callDeepSeek(h.db, h.deepSeekKey, req.Message)
		if err == nil {
			response.Success(c, gin.H{
				"response": map[string]string{"intro": "", "body": answer, "suggestion": ""},
				"source":   "deepseek",
			})
			return
		}
		logger.Warn.Printf("[ai] DeepSeek failed, falling back to rules: %v", err)
	}

	// Fallback to rules engine
	result := generateCopilotResponse(h.db, req.Message)
	response.Success(c, gin.H{
		"response":   result,
		"source":     "rules_engine",
	})
}
