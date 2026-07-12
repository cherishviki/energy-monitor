 package handler
 
 import (
 	"strconv"
 
 	"github.com/gin-gonic/gin"
 
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/service"
 	"github.com/energy-monitor/backend/pkg/response"
 )
 
 type AlertHandler struct {
 	svc *service.AlertService
 }
 
 func NewAlertHandler(svc *service.AlertService) *AlertHandler {
 	return &AlertHandler{svc: svc}
 }
 
func (h *AlertHandler) ListAlerts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	severity := c.DefaultQuery("severity", "")
	startDate := c.DefaultQuery("start_date", "")
	endDate := c.DefaultQuery("end_date", "")
	alerts, total, err := h.svc.ListAlerts(page, pageSize, severity, startDate, endDate)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	sevCounts, _ := h.svc.CountBySeverity()
	c.JSON(200, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"alerts":          alerts,
			"severity_counts": sevCounts,
		},
		"meta": gin.H{
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

func (h *AlertHandler) ListActive(c *gin.Context) {
	active, total, err := h.svc.ListActiveAlerts(100)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, gin.H{"alerts": active, "total": total})
}
 
 func (h *AlertHandler) Confirm(c *gin.Context) {
 	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
 	userID, _ := c.Get("user_id")
 	if err := h.svc.ConfirmAlert(id, userID.(int64)); err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, nil)
 }
 
func (h *AlertHandler) Resolve(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	userID, _ := c.Get("user_id")
	var req struct {
		Note string `json:"note"`
	}
	c.ShouldBindJSON(&req)
	if err := h.svc.ResolveAlert(id, userID.(int64), req.Note); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, nil)
}
 
 func (h *AlertHandler) ListRules(c *gin.Context) {
 	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
 	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
 	rules, total, err := h.svc.ListRules(page, pageSize)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.SuccessPaginated(c, rules, total, page, pageSize)
 }
 
 func (h *AlertHandler) CreateRule(c *gin.Context) {
 	var rule model.AlertRule
 	if err := c.ShouldBindJSON(&rule); err != nil {
 		response.BadRequest(c, err.Error())
 		return
 	}
 	id, err := h.svc.CreateRule(&rule)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, gin.H{"id": id})
 }
