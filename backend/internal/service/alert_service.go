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
 
func (s *AlertService) ListAlerts(page, pageSize int, severity, startDate, endDate string) ([]model.Alert, int, error) {
	return s.alertRepo.ListAlerts(page, pageSize, severity, startDate, endDate)
}

func (s *AlertService) ListActiveAlerts(limit int) ([]model.Alert, int, error) {
	alerts, err := s.alertRepo.ListActiveAlerts(limit)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.alertRepo.CountActiveAlerts()
	if err != nil {
		return nil, 0, err
	}
	return alerts, total, nil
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

func (s *AlertService) CountBySeverity() (map[string]int, error) {
	return s.alertRepo.CountBySeverity()
}

func (s *AlertService) ResolveAlert(id, userID int64, note string) error {
	return s.alertRepo.ResolveAlert(id, userID, note)
}
