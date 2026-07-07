 package service
 
 import (
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/repository/postgres"
 )
 
 type AlertService struct {
 	alertRepo *postgres.AlertRepo
 }
 
 func NewAlertService(repo *postgres.AlertRepo) *AlertService {
 	return &AlertService{alertRepo: repo}
 }
 
 func (s *AlertService) ListAlerts(page, pageSize int) ([]model.Alert, int, error) {
 	return s.alertRepo.ListAlerts(page, pageSize)
 }
 
 func (s *AlertService) ListRules(page, pageSize int) ([]model.AlertRule, int, error) {
 	return s.alertRepo.ListRules(page, pageSize)
 }
 
 func (s *AlertService) CreateRule(rule *model.AlertRule) (int64, error) {
 	return s.alertRepo.CreateRule(rule)
 }
 
 func (s *AlertService) ConfirmAlert(id, userID int64) error {
 	return s.alertRepo.ConfirmAlert(id, userID)
 }
 
 func (s *AlertService) ResolveAlert(id int64, note string) error {
 	return s.alertRepo.ResolveAlert(id, note)
 }
