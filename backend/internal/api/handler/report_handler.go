 package handler
 
import (
 	"database/sql"
 	"fmt"
 	"os"
 	"path/filepath"
	"strconv"
 	"time"

	"github.com/gin-gonic/gin"

 )
import (
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/service"
 	"github.com/energy-monitor/backend/pkg/logger"
 	"github.com/energy-monitor/backend/pkg/response"
)

type ReportHandler struct {
	svc *service.ReportService
 	db  *sql.DB
}

 func NewReportHandler(svc *service.ReportService, db *sql.DB) *ReportHandler {
 	return &ReportHandler{svc: svc, db: db}
}

func (h *ReportHandler) List(c *gin.Context) {
 	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
 	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
 	reports, total, err := h.svc.List(page, pageSize)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.SuccessPaginated(c, reports, total, page, pageSize)
 }
 
func (h *ReportHandler) Generate(c *gin.Context) {
	var rpt model.Report
	if err := c.ShouldBindJSON(&rpt); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	userID, _ := c.Get("user_id")
	rpt.GeneratedBy = userID.(int64)
 	if rpt.Parameters == "" {
 		rpt.Parameters = "{}"
 	}
 	// Create reports directory
	reportsDir := "reports"
	os.MkdirAll(reportsDir, 0755)
 
 	// Generate CSV with BOM (UTF-8 \xEF\xBB\xBF) for Excel compatibility
 	csvContent := buildReportCSV(h.db, &rpt)

 	id, err := h.svc.Create(&rpt)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 
 	filename := fmt.Sprintf("report_%d.csv", id)
 	absPath := filepath.Join(reportsDir, filename)
 	if err := os.WriteFile(absPath, []byte(csvContent), 0644); err != nil {
 		response.ServerError(c, "写入报告文件失败")
 		return
 	}
 
 	if err := h.svc.UpdateFilePath(id, absPath); err != nil {
 		logger.Error.Printf("[report] update file path: %v", err)
 	}

 	rpt.Status = "completed"
 	rpt.FilePath = absPath
 	rpt.FileFormat = "csv"
	response.Success(c, gin.H{"id": id, "file_path": rpt.FilePath})
}
 
 func (h *ReportHandler) Delete(c *gin.Context) {
 	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
 	if err != nil {
 		response.BadRequest(c, "invalid id")
 		return
 	}
 	if err := h.svc.Delete(id); err != nil {
 		response.ServerError(c, "删除报告失败")
 		return
 	}
 	response.Success(c, gin.H{"message": "报告已删除"})
 }

func (h *ReportHandler) Download(c *gin.Context) {
 	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
 	if err != nil {
 		response.BadRequest(c, "invalid id")
 		return
 	}
 	rpt, err := h.svc.FindByID(id)
 	if err != nil {
 		response.BadRequest(c, "报告不存在")
 		return
 	}
 	if rpt.FilePath == "" {
 		response.BadRequest(c, "报告文件不存在")
 		return
 	}
 	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="report_%d.csv"`, id))
 	c.Header("Content-Type", "text/csv; charset=utf-8")
 	c.File(rpt.FilePath)
 }

func buildReportCSV(db *sql.DB, rpt *model.Report) string {
 	var buf string
 	buf = "\xEF\xBB\xBF能耗报告\n"
 	buf += fmt.Sprintf("报告名称,%s\n", rpt.ReportName)
 	buf += fmt.Sprintf("日期范围,%s ~ %s\n", rpt.PeriodStart, rpt.PeriodEnd)
 	buf += fmt.Sprintf("生成时间,%s\n\n", time.Now().Format("2006-01-02 15:04:05"))
 
 	// Energy type summary
	buf += "能源类型消耗汇总\n"
	buf += "能源类型,单位,消耗值\n"
	rows, err := db.Query(`SELECT t.type_name, COALESCE(t.unit,''), COALESCE(SUM(d.value),0)
		FROM energy_types t LEFT JOIN manual_data_entries d ON t.id=d.energy_type_id AND d.reading_time >= $1 AND d.reading_time <= $2
		GROUP BY t.id, t.type_name, t.unit ORDER BY t.id`, rpt.PeriodStart+" 00:00:00", rpt.PeriodEnd+" 23:59:59")
	if err == nil {
		defer rows.Close()
 		for rows.Next() {
 			var name, unit string
 			var val float64
 			rows.Scan(&name, &unit, &val)
 			buf += fmt.Sprintf("%s,%s,%.2f\n", name, unit, val)
 		}
 	}
 	buf += "\n"
 
	// Alert summary
	buf += "告警汇总\n"
	buf += "级别,数量\n"
	arows, err := db.Query(`SELECT severity, COUNT(*) FROM alerts WHERE alert_time >= $1 AND alert_time <= $2 GROUP BY severity ORDER BY severity`,
		rpt.PeriodStart+" 00:00:00", rpt.PeriodEnd+" 23:59:59")
	if err == nil {
		defer arows.Close()
 		for arows.Next() {
 			var sev string
 			var cnt int
 			arows.Scan(&sev, &cnt)
 			buf += fmt.Sprintf("%s,%d\n", sev, cnt)
 		}
 	}
 	buf += "\n"
 
 	// KPI summary
	buf += "KPI完成情况\n"
	buf += "产线,能源类型,目标值,实际值,完成率\n"
	krows, err := db.Query(`SELECT pl.line_name, et.type_name, k.target_value, COALESCE(k.actual_value,0),
		CASE WHEN k.target_value>0 THEN ROUND(k.actual_value/k.target_value*100,1) ELSE 0 END
		JOIN energy_types et ON k.energy_type_id=et.id
		WHERE k.target_period >= $1::date AND k.target_period <= $2::date
		ORDER BY pl.line_name`,
		rpt.PeriodStart, rpt.PeriodEnd)
	if err == nil {
 		defer krows.Close()
 		for krows.Next() {
 			var line, etype string
 			var target, actual, rate float64
 			krows.Scan(&line, &etype, &target, &actual, &rate)
 			buf += fmt.Sprintf("%s,%s,%.2f,%.2f,%.1f%%\n", line, etype, target, actual, rate)
 		}
 	}
 
 	return buf
 }
