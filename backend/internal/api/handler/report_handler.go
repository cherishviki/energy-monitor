 package handler
 
import (
 	"database/sql"
 	"fmt"
 	"os"
 	"path/filepath"
	"strconv"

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
 	csvContent := buildReportHTML(h.db, &rpt)

 	id, err := h.svc.Create(&rpt)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 
 	filename := fmt.Sprintf("report_%d.html", id)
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
 	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="report_%d.html"`, id))
 	c.Header("Content-Type", "text/html; charset=utf-8")
 	c.File(rpt.FilePath)
 }

