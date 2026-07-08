package handler

import (
	"database/sql"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/energy-monitor/backend/internal/model"
	"github.com/energy-monitor/backend/internal/repository/postgres"
	"github.com/energy-monitor/backend/pkg/response"
)

type UserHandler struct {
	userRepo *postgres.UserRepo
	db       *sql.DB
}

func NewUserHandler(userRepo *postgres.UserRepo, db *sql.DB) *UserHandler {
	return &UserHandler{userRepo: userRepo, db: db}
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

func (h *UserHandler) Create(c *gin.Context) {
	var req model.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if req.Username == "" || req.Password == "" {
		response.BadRequest(c, "用户名和密码不能为空")
		return
	}
	if req.RoleID <= 0 {
		req.RoleID = 3
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.ServerError(c, "密码加密失败")
		return
	}

	user := &model.User{
		Username:     req.Username,
		PasswordHash: string(hash),
		RoleID:       req.RoleID,
		RealName:     req.RealName,
		Phone:        req.Phone,
		Email:        req.Email,
		Status:       1,
	}
	id, err := h.userRepo.Create(user)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, gin.H{"id": id})
}
