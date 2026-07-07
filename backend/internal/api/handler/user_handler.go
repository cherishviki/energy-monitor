 package handler
 
 import (
 	"strconv"
 
 	"github.com/gin-gonic/gin"
 
 	"github.com/energy-monitor/backend/internal/repository/postgres"
 	"github.com/energy-monitor/backend/pkg/response"
 )
 
 type UserHandler struct {
 	userRepo *postgres.UserRepo
 	authSvc  *struct{ userRepo *postgres.UserRepo }
 }
 
 func NewUserHandler(userRepo *postgres.UserRepo) *UserHandler {
 	return &UserHandler{userRepo: userRepo}
 }
 
 func (h *UserHandler) List(c *gin.Context) {
 	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
 	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
 	users, total, err := h.userRepo.List(page, pageSize)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.SuccessPaginated(c, users, total, page, pageSize)
 }
 
 func (h *UserHandler) Delete(c *gin.Context) {
 	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
 	if err != nil {
 		response.BadRequest(c, "invalid id")
 		return
 	}
 	if err := h.userRepo.Delete(id); err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, nil)
 }
