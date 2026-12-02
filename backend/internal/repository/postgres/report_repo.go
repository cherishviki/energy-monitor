 package postgres
 
 import (
 	"database/sql"
 	"github.com/energy-monitor/backend/internal/model"
 )
 
 type ReportRepo struct {
 	db *sql.DB
 }
 
 func NewReportRepo(db *sql.DB) *ReportRepo {
 	return &ReportRepo{db: db}
 }
 
 func (r *ReportRepo) List(page, pageSize int) ([]model.Report, int, error) {
 	var total int
 	r.db.QueryRow("SELECT COUNT(*) FROM reports").Scan(&total)
 	offset := (page - 1) * pageSize
 	rows, err := r.db.Query("SELECT id, report_name, report_type, period_start, period_end, COALESCE(parameters,'{}'), COALESCE(file_path,''), COALESCE(file_format,'pdf'), status, COALESCE(error_message,''), generated_by, created_at FROM reports ORDER BY created_at DESC LIMIT $1 OFFSET $2", pageSize, offset)
 	if err != nil {
 		return nil, 0, err
 	}
 	defer rows.Close()
 	var reports []model.Report
 	for rows.Next() {
 		var rpt model.Report
 		if err := rows.Scan(&rpt.ID, &rpt.ReportName, &rpt.ReportType, &rpt.PeriodStart, &rpt.PeriodEnd, &rpt.Parameters, &rpt.FilePath, &rpt.FileFormat, &rpt.Status, &rpt.ErrorMessage, &rpt.GeneratedBy, &rpt.CreatedAt); err != nil {
 			return nil, 0, err
 		}
 		reports = append(reports, rpt)
 	}
 	return reports, total, nil
 }
 
func (r *ReportRepo) Create(rpt *model.Report) (int64, error) {
	var id int64
 	err := r.db.QueryRow("INSERT INTO reports(report_name, report_type, period_start, period_end, parameters, file_format, file_path, status, generated_by) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id",
 		rpt.ReportName, rpt.ReportType, rpt.PeriodStart, rpt.PeriodEnd, rpt.Parameters, rpt.FileFormat, rpt.FilePath, rpt.Status, rpt.GeneratedBy).Scan(&id)
	return id, err
}
 
 func (r *ReportRepo) FindByID(id int64) (*model.Report, error) {
 	var rpt model.Report
 	err := r.db.QueryRow("SELECT id, report_name, report_type, period_start, period_end, COALESCE(parameters,'{}'), COALESCE(file_path,''), COALESCE(file_format,'pdf'), status, COALESCE(error_message,''), generated_by, created_at FROM reports WHERE id=$1", id).
 		Scan(&rpt.ID, &rpt.ReportName, &rpt.ReportType, &rpt.PeriodStart, &rpt.PeriodEnd, &rpt.Parameters, &rpt.FilePath, &rpt.FileFormat, &rpt.Status, &rpt.ErrorMessage, &rpt.GeneratedBy, &rpt.CreatedAt)
 	if err != nil {
 		return nil, err
 	}
 	return &rpt, nil
 }
 
func (r *ReportRepo) UpdateFilePath(id int64, filePath string) error {
	_, err := r.db.Exec("UPDATE reports SET file_path=$1, status='completed' WHERE id=$2", filePath, id)
	return err
}
 
 func (r *ReportRepo) Delete(id int64) error {
 	_, err := r.db.Exec("DELETE FROM reports WHERE id=$1", id)
 	return err
 }
