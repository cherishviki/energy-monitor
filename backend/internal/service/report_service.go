 package service
 
 import (
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/repository/postgres"
 )
 
 type ReportService struct {
 	reportRepo *postgres.ReportRepo
 }
 
 func NewReportService(repo *postgres.ReportRepo) *ReportService {
 	return &ReportService{reportRepo: repo}
 }
 
 func (s *ReportService) List(page, pageSize int) ([]model.Report, int, error) {
 	return s.reportRepo.List(page, pageSize)
 }
 
func (s *ReportService) Create(rpt *model.Report) (int64, error) {
	if rpt.Status == "" {
		rpt.Status = "pending"
	}
	return s.reportRepo.Create(rpt)
}
 
 func (s *ReportService) FindByID(id int64) (*model.Report, error) {
 	return s.reportRepo.FindByID(id)
 }
