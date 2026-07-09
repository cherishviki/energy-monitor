package handler

import (
	"database/sql"
	"math/rand"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/energy-monitor/backend/internal/model"
	"github.com/energy-monitor/backend/internal/repository/postgres"
	"github.com/energy-monitor/backend/pkg/response"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

const passwordChars = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghjkmnpqrstuvwxyz23456789!@#$%"

func generateRandomPassword(length int) string {
	if length < 8 {
		length = 10
	}
	pwd := make([]byte, length)
	for i := range pwd {
		pwd[i] = passwordChars[rng.Intn(len(passwordChars))]
	}
	return string(pwd)
}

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

func (h *UserHandler) Create(c *gin.Context) {
	var req model.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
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

// Application management
func (h *UserHandler) ListApplications(c *gin.Context) {
	status := c.DefaultQuery("status", "")
	apps, err := h.userRepo.ListApplications(status)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, apps)
}

func (h *UserHandler) ApproveApplication(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	adminID, _ := c.Get("user_id")

	app, err := h.userRepo.GetApplicationByID(id)
	if err != nil {
		response.BadRequest(c, "申请不存在")
		return
	}
	if app.Status != "pending" {
		response.BadRequest(c, "该申请已被处理")
		return
	}

	password := generateRandomPassword(10)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		response.ServerError(c, "密码生成失败")
		return
	}

	user := &model.User{
		Username:     app.Username,
		PasswordHash: string(hash),
		RoleID:       3,
		RealName:     app.RealName,
		Phone:        app.Phone,
		Email:        app.Email,
		Status:       1,
	}
	if _, err := h.userRepo.Create(user); err != nil {
		response.ServerError(c, "创建用户失败")
		return
	}

	if err := h.userRepo.ApproveApplication(id, adminID.(int64)); err != nil {
		response.ServerError(c, "更新申请状态失败")
		return
	}

	response.Success(c, gin.H{
		"message":          "审批通过",
		"username":         app.Username,
		"generated_password": password,
	})
}

func (h *UserHandler) RejectApplication(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	adminID, _ := c.Get("user_id")

	var req struct {
		Remark string `json:"remark"`
	}
	c.ShouldBindJSON(&req)
	if req.Remark == "" {
		req.Remark = "管理员未填写原因"
	}

	if err := h.userRepo.RejectApplication(id, adminID.(int64), req.Remark); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, gin.H{"message": "已拒绝申请"})
}

func (h *UserHandler) UpdateRole(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	var req struct {
		RoleID int64 `json:"role_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if req.RoleID < 1 || req.RoleID > 4 {
		response.BadRequest(c, "无效的角色ID")
		return
	}
	if err := h.userRepo.UpdateRole(id, req.RoleID); err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.Success(c, gin.H{"message": "角色更新成功"})
}
 
 func (h *UserHandler) ResetPassword(c *gin.Context) {
 	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
 	if err != nil {
 		response.BadRequest(c, "invalid id")
 		return
 	}
 	password := generateRandomPassword(10)
 	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
 	if err != nil {
 		response.ServerError(c, "密码生成失败")
 		return
 	}
 	if err := h.userRepo.UpdatePassword(id, string(hash)); err != nil {
 		response.ServerError(c, "密码重置失败")
 		return
 	}
 	response.Success(c, gin.H{
 		"message":          "密码已重置",
 		"generated_password": password,
 	})
 }
 
 func (h *UserHandler) DeleteApplication(c *gin.Context) {
 	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
 	if err != nil {
 		response.BadRequest(c, "invalid id")
 		return
 	}
 	app, err := h.userRepo.GetApplicationByID(id)
 	if err != nil {
 		response.BadRequest(c, "申请记录不存在")
 		return
 	}
 	if app.Status == "pending" {
 		response.BadRequest(c, "不能删除待审批的申请")
 		return
 	}
 	if err := h.userRepo.DeleteApplication(id); err != nil {
 		response.ServerError(c, "删除失败")
 		return
 	}
 	response.Success(c, gin.H{"message": "申请记录已删除"})
 }
