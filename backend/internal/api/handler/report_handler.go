 package handler
 
 import (
 	"strconv"
 
 	"github.com/gin-gonic/gin"
 
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/service"
 	"github.com/energy-monitor/backend/pkg/response"
 )
 
 type ReportHandler struct {
 	svc *service.ReportService
 }
 
 func NewReportHandler(svc *service.ReportService) *ReportHandler {
 	return &ReportHandler{svc: svc}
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
 	rpt.Status = "completed"
 	rpt.FilePath = "/tmp/reports/" + rpt.ReportName + "." + rpt.FileFormat
 	id, err := h.svc.Create(&rpt)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, gin.H{"id": id, "file_path": rpt.FilePath})
 }
