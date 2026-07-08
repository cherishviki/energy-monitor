package service

import "github.com/energy-monitor/backend/internal/model"

func (s *AuthService) Apply(req *model.AccountApplication) (int64, error) {
	return s.userRepo.CreateApplication(req)
}
