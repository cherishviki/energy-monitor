 package handler
 
 import (
 	"github.com/gin-gonic/gin"
 
 	"github.com/energy-monitor/backend/internal/service"
 	"github.com/energy-monitor/backend/pkg/response"
 )
 
 type EnergyHandler struct {
 	svc *service.EnergyService
 }
 
 func NewEnergyHandler(svc *service.EnergyService) *EnergyHandler {
 	return &EnergyHandler{svc: svc}
 }
 
 func (h *EnergyHandler) Summary(c *gin.Context) {
 	start := c.DefaultQuery("start", "2026-01-01")
 	end := c.DefaultQuery("end", "2026-12-31")
 	summaries, err := h.svc.GetSummary(start, end)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, summaries)
 }
 
 func (h *EnergyHandler) Types(c *gin.Context) {
 	types, err := h.svc.GetTypes()
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, types)
 }
