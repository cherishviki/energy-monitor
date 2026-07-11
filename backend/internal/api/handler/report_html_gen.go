package handler

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/energy-monitor/backend/internal/model"
)

func buildReportHTML(db *sql.DB, rpt *model.Report) string {
	var b strings.Builder
	now := time.Now().Format("2006-01-02 15:04:05")

	b.WriteString("<!DOCTYPE html>\n<html lang=\"zh-CN\">\n<head><meta charset=\"UTF-8\"><title>")
	b.WriteString(rpt.ReportName)
	b.WriteString("</title>\n<style>\n")
	b.WriteString(`*{margin:0;padding:0;box-sizing:border-box}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;background:#f0f2f5;padding:30px;color:#1a1a2e}
.page{max-width:880px;margin:0 auto;background:#fff;border-radius:10px;box-shadow:0 2px 10px rgba(0,0,0,0.06);overflow:hidden}
.header{background:linear-gradient(135deg,#1a1a2e,#16213e);color:#fff;padding:28px 36px}
.header h1{font-size:20px;font-weight:700;margin-bottom:4px}
.header p{font-size:13px;opacity:.7;margin:2px 0}
.section{padding:24px 36px;border-bottom:1px solid #eee}
.section:last-child{border-bottom:none}
.section h2{font-size:15px;font-weight:600;margin-bottom:16px;display:flex;align-items:center;gap:8px}
.section h2:before{content:"";width:3px;height:16px;background:linear-gradient(180deg,#4361ee,#3a0ca3);border-radius:2px;display:inline-block}
table{width:100%;border-collapse:collapse;font-size:13px}
th{background:#f8f9ff;color:#1a1a2e;font-weight:600;text-align:left;padding:8px 12px;border-bottom:2px solid #dee2ed}
td{padding:8px 12px;border-bottom:1px solid #eee;color:#444}
tr:last-child td{border-bottom:none}
.num{text-align:right;font-family:SF Mono,monospace;font-size:12px}
.bar-row{display:flex;align-items:center;gap:8px;margin:5px 0}
.bar-label{width:90px;text-align:right;font-size:13px;color:#333;flex-shrink:0}
.bar-track{flex:1;height:22px;background:#eef0f5;border-radius:4px;overflow:hidden;position:relative}
.bar-fill{height:100%;background:linear-gradient(90deg,#4361ee,#3a0ca3);border-radius:4px;transition:width .5s ease;min-width:4px}
.bar-fill-critical{background:linear-gradient(90deg,#e17055,#d63031)}
.bar-fill-warning{background:linear-gradient(90deg,#fdcb6e,#e17055)}
.bar-fill-info{background:linear-gradient(90deg,#74b9ff,#4361ee)}
.bar-value{width:70px;text-align:right;font-size:12px;font-weight:600;color:#4361ee;flex-shrink:0}
.badge{padding:2px 8px;border-radius:8px;font-size:11px;font-weight:500}
.badge-critical{background:#fff0f0;color:#d63031}
.badge-warning{background:#fff8e1;color:#e17055}
.badge-info{background:#f0f4ff;color:#4361ee}
.footer{background:#f8f9ff;padding:16px 36px;font-size:12px;color:#889;text-align:center}
.footer span{color:#4361ee;font-weight:600}
</style></head><body><div class="page">`)

	b.WriteString("<div class=\"header\">")
	b.WriteString("<h1>能耗监测报告</h1>")
	b.WriteString("<p>报告名称：" + rpt.ReportName + "</p>")
	b.WriteString("<p>统计周期：" + rpt.PeriodStart + " ~ " + rpt.PeriodEnd + "</p>")
	b.WriteString("<p>生成时间：" + now + "</p>")
	b.WriteString("</div>")

	// Energy summary
	var enames, eunits []string
	var evals []float64
	rows, err := db.Query("SELECT t.type_name, COALESCE(t.unit,''), COALESCE(SUM(d.value),0) FROM energy_types t LEFT JOIN manual_data_entries d ON t.id=d.energy_type_id AND d.reading_time >= $1 AND d.reading_time <= $2 GROUP BY t.id, t.type_name, t.unit ORDER BY t.id",
		rpt.PeriodStart+" 00:00:00", rpt.PeriodEnd+" 23:59:59")
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var n, u string
			var v float64
			rows.Scan(&n, &u, &v)
			enames = append(enames, n)
			eunits = append(eunits, u)
			evals = append(evals, v)
		}
	}

	if len(evals) > 0 {
		b.WriteString("<div class=\"section\"><h2>能源消耗汇总</h2>")
		maxVal := 1.0
		for _, v := range evals {
			if v > maxVal {
				maxVal = v
			}
		}
		for i, v := range evals {
			pct := v / maxVal * 100
			label := enames[i]
			unit := ""
			if i < len(eunits) {
				unit = " " + eunits[i]
			}
			b.WriteString("<div class=\"bar-row\">")
			b.WriteString("<span class=\"bar-label\">" + label + "</span>")
			b.WriteString("<div class=\"bar-track\"><div class=\"bar-fill\" style=\"width:" + fmt.Sprintf("%.0f", pct) + "%\"></div></div>")
			b.WriteString("<span class=\"bar-value\">" + fmt.Sprintf("%.1f", v) + unit + "</span>")
			b.WriteString("</div>")
		}

		b.WriteString("<table style=\"margin-top:16px\"><thead><tr><th>能源类型</th><th>单位</th><th class=\"num\">消耗值</th></tr></thead><tbody>")
		for i, n := range enames {
			u := ""
			v := 0.0
			if i < len(eunits) {
				u = eunits[i]
			}
			if i < len(evals) {
				v = evals[i]
			}
			b.WriteString("<tr><td>" + n + "</td><td>" + u + "</td><td class=\"num\">" + fmt.Sprintf("%.2f", v) + "</td></tr>")
		}
		b.WriteString("</tbody></table></div>")
	}

	// Alert summary
	var aSevs, aLbls []string
	var aCnts []int
	arows, err := db.Query("SELECT severity, COUNT(*) FROM alerts WHERE alert_time >= $1 AND alert_time <= $2 GROUP BY severity ORDER BY severity",
		rpt.PeriodStart+" 00:00:00", rpt.PeriodEnd+" 23:59:59")
	if err == nil {
		defer arows.Close()
		for arows.Next() {
			var s string
			var c int
			arows.Scan(&s, &c)
			aSevs = append(aSevs, s)
			aCnts = append(aCnts, c)
			switch s {
			case "critical":
				aLbls = append(aLbls, "严重")
			case "warning":
				aLbls = append(aLbls, "警告")
			case "info":
				aLbls = append(aLbls, "提示")
			default:
				aLbls = append(aLbls, s)
			}
		}
	}

	if len(aSevs) > 0 {
		b.WriteString("<div class=\"section\"><h2>告警汇总</h2>")
		maxAlert := 1.0
		for _, c := range aCnts {
			if float64(c) > maxAlert {
				maxAlert = float64(c)
			}
		}
		for i, s := range aSevs {
			pct := float64(aCnts[i]) / maxAlert * 100
			lbl := aLbls[i]
			fillClass := "bar-fill"
			badgeClass := "badge badge-info"
			switch s {
			case "critical":
				fillClass = "bar-fill bar-fill-critical"
				badgeClass = "badge badge-critical"
			case "warning":
				fillClass = "bar-fill bar-fill-warning"
				badgeClass = "badge badge-warning"
			case "info":
				fillClass = "bar-fill bar-fill-info"
				badgeClass = "badge badge-info"
			}
			b.WriteString("<div class=\"bar-row\">")
			b.WriteString("<span class=\"" + badgeClass + "\">" + lbl + "</span>")
			b.WriteString("<div class=\"bar-track\"><div class=\"" + fillClass + "\" style=\"width:" + fmt.Sprintf("%.0f", pct) + "%\"></div></div>")
			b.WriteString("<span class=\"bar-value\">" + fmt.Sprintf("%d", aCnts[i]) + "</span>")
			b.WriteString("</div>")
		}

		b.WriteString("<table style=\"margin-top:16px\"><thead><tr><th>级别</th><th class=\"num\">数量</th></tr></thead><tbody>")
		for i, s := range aSevs {
			cls := "badge badge-info"
			sv := aLbls[i]
			switch s {
			case "critical":
				cls = "badge badge-critical"
			case "warning":
				cls = "badge badge-warning"
			}
			b.WriteString("<tr><td><span class=\"" + cls + "\">" + sv + "</span></td><td class=\"num\">" + fmt.Sprintf("%d", aCnts[i]) + "</td></tr>")
		}
		b.WriteString("</tbody></table></div>")
	}

	b.WriteString("<div class=\"footer\">能源化工企业能耗监测与优化系统 · <span>AI Engine</span></div></div></body></html>")
	return b.String()
}