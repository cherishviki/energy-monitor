 package handler
 
 import (
 	"github.com/gin-gonic/gin"
 
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/service"
 	"github.com/energy-monitor/backend/pkg/response"
 )
 
 type ProductionHandler struct {
 	svc *service.ProductionService
 }
 
 func NewProductionHandler(svc *service.ProductionService) *ProductionHandler {
 	return &ProductionHandler{svc: svc}
 }
 
 func (h *ProductionHandler) ListLines(c *gin.Context) {
 	lines, err := h.svc.ListLines()
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, lines)
 }
 
 func (h *ProductionHandler) CreateLine(c *gin.Context) {
 	var l model.ProductionLine
 	if err := c.ShouldBindJSON(&l); err != nil {
 		response.BadRequest(c, err.Error())
 		return
 	}
 	id, err := h.svc.CreateLine(&l)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, gin.H{"id": id})
 }
 
 func (h *ProductionHandler) ListTeams(c *gin.Context) {
 	teams, err := h.svc.ListTeams()
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, teams)
 }
 
 func (h *ProductionHandler) CreateTeam(c *gin.Context) {
 	var t model.Team
 	if err := c.ShouldBindJSON(&t); err != nil {
 		response.BadRequest(c, err.Error())
 		return
 	}
 	id, err := h.svc.CreateTeam(&t)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, gin.H{"id": id})
 }
 
 func (h *ProductionHandler) BindLineTeam(c *gin.Context) {
 	var req struct {
 		LineID int64  `json:"line_id" binding:"required"`
 		TeamID int64  `json:"team_id" binding:"required"`
 		Date   string `json:"date"`
 	}
 	if err := c.ShouldBindJSON(&req); err != nil {
 		response.BadRequest(c, err.Error())
 		return
 	}
 	if err := h.svc.BindLineTeam(req.LineID, req.TeamID, req.Date); err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, nil)
 }
