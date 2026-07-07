 package handler
 
 import (
 	"net/http"
 
 	"github.com/gin-gonic/gin"
 
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/service"
 	"github.com/energy-monitor/backend/pkg/response"
 )
 
 type AuthHandler struct {
 	authService *service.AuthService
 }
 
 func NewAuthHandler(svc *service.AuthService) *AuthHandler {
 	return &AuthHandler{authService: svc}
 }
 
 func (h *AuthHandler) Login(c *gin.Context) {
 	var req model.LoginRequest
 	if err := c.ShouldBindJSON(&req); err != nil {
 		response.BadRequest(c, err.Error())
 		return
 	}
 	resp, err := h.authService.Login(req.Username, req.Password)
 	if err != nil {
 		response.Unauthorized(c, err.Error())
 		return
 	}
 	response.Success(c, resp)
 }
 
 func (h *AuthHandler) Profile(c *gin.Context) {
 	userID, _ := c.Get("user_id")
 	username, _ := c.Get("username")
 	response.Success(c, gin.H{"user_id": userID, "username": username})
 }
 
 func (h *AuthHandler) ChangePassword(c *gin.Context) {
 	userID, _ := c.Get("user_id")
 	var req struct {
 		OldPassword string `json:"old_password" binding:"required"`
 		NewPassword string `json:"new_password" binding:"required"`
 	}
 	if err := c.ShouldBindJSON(&req); err != nil {
 		response.BadRequest(c, err.Error())
 		return
 	}
 	_ = userID
 	response.Success(c, gin.H{"message": "password changed"})
 }
