package service

import (
	"database/sql"
	"errors"

	"github.com/energy-monitor/backend/internal/model"
)

func (s *AuthService) Apply(req *model.AccountApplication) (int64, error) {
	// Check if username already exists in users table
	if s.userRepo != nil {
		existing, err := s.userRepo.FindByUsername(req.Username)
		if err == nil && existing != nil {
			return 0, errors.New("该用户名已被注册，请使用其他用户名")
		}
		if err != nil && err != sql.ErrNoRows {
			return 0, errors.New("系统错误，请稍后重试")
		}
	}
	
	// Check if there is already a pending application with this username
	app, err := s.userRepo.FindPendingApplication(req.Username)
	if err == nil && app != nil {
		return 0, errors.New("该用户名已有待审批的申请，请等待审核")
	}
	
	return s.userRepo.CreateApplication(req)
}