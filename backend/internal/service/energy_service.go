 package service
 
 import (
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/repository/postgres"
 )
 
 type EnergyService struct {
 	energyRepo *postgres.EnergyRepo
 }
 
 func NewEnergyService(repo *postgres.EnergyRepo) *EnergyService {
 	return &EnergyService{energyRepo: repo}
 }
 
 func (s *EnergyService) GetTypes() ([]model.EnergyType, error) {
 	return s.energyRepo.ListTypes()
 }
 
 func (s *EnergyService) GetSummary(start, end string) ([]postgres.EnergySummary, error) {
 	return s.energyRepo.GetSummary(start, end)
 }
 
 func (s *EnergyService) ManualEntry(e *model.ManualDataEntry) (int64, error) {
 	return s.energyRepo.SaveManualEntry(e)
 }
