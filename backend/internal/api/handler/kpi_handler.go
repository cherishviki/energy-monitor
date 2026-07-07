 package handler
 
 import (
 	"github.com/gin-gonic/gin"
 
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/service"
 	"github.com/energy-monitor/backend/pkg/response"
 )
 
 type KpiHandler struct {
 	svc *service.KpiService
 }
 
 func NewKpiHandler(svc *service.KpiService) *KpiHandler {
 	return &KpiHandler{svc: svc}
 }
 
 func (h *KpiHandler) List(c *gin.Context) {
 	kpis, err := h.svc.List()
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, kpis)
 }
 
 func (h *KpiHandler) Create(c *gin.Context) {
 	var k model.KpiTarget
 	if err := c.ShouldBindJSON(&k); err != nil {
 		response.BadRequest(c, err.Error())
 		return
 	}
 	userID, _ := c.Get("user_id")
 	k.CreatedBy = userID.(int64)
 	id, err := h.svc.Create(&k)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, gin.H{"id": id})
 }
