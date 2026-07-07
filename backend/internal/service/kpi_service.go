 package service
 
 import (
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/repository/postgres"
 )
 
 type KpiService struct {
 	kpiRepo *postgres.KpiRepo
 }
 
 func NewKpiService(repo *postgres.KpiRepo) *KpiService {
 	return &KpiService{kpiRepo: repo}
 }
 
 func (s *KpiService) List() ([]model.KpiTarget, error) {
 	return s.kpiRepo.List()
 }
 
 func (s *KpiService) Create(k *model.KpiTarget) (int64, error) {
 	return s.kpiRepo.Create(k)
 }
