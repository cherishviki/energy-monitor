 package service
 
 import (
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/repository/postgres"
 )
 
 type ProductionService struct {
 	repo *postgres.ProductionRepo
 }
 
 func NewProductionService(repo *postgres.ProductionRepo) *ProductionService {
 	return &ProductionService{repo: repo}
 }
 
 func (s *ProductionService) ListLines() ([]model.ProductionLine, error) {
 	return s.repo.ListLines()
 }
 
 func (s *ProductionService) CreateLine(l *model.ProductionLine) (int64, error) {
 	return s.repo.CreateLine(l)
 }
 
 func (s *ProductionService) ListTeams() ([]model.Team, error) {
 	return s.repo.ListTeams()
 }
 
 func (s *ProductionService) CreateTeam(t *model.Team) (int64, error) {
 	return s.repo.CreateTeam(t)
 }
 
 func (s *ProductionService) BindLineTeam(lineID, teamID int64, date string) error {
 	return s.repo.BindLineTeam(lineID, teamID, date)
 }
