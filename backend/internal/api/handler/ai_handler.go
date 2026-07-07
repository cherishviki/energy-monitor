 package handler
 
 import (
 	"github.com/gin-gonic/gin"
 
 	"github.com/energy-monitor/backend/pkg/response"
 )
 
 type AIHandler struct{}
 
 func NewAIHandler() *AIHandler {
 	return &AIHandler{}
 }
 
 func (h *AIHandler) AnomalyCurrent(c *gin.Context) {
 	response.Success(c, gin.H{"status": "AI anomaly detection not yet deployed"})
 }
 
 func (h *AIHandler) ScheduleOptimize(c *gin.Context) {
 	response.Success(c, gin.H{"status": "AI schedule optimization not yet deployed"})
 }
 
 func (h *AIHandler) RecommendPlan(c *gin.Context) {
 	response.Success(c, gin.H{"status": "AI recommendation not yet deployed"})
 }
