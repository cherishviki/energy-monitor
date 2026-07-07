 package model
 
 import "time"
 
 type Report struct {
 	ID           int64      `json:"id"`
 	ReportName   string     `json:"report_name"`
 	ReportType   string     `json:"report_type"`
 	PeriodStart  string     `json:"period_start"`
 	PeriodEnd    string     `json:"period_end"`
 	Parameters   string     `json:"parameters"`
 	FilePath     string     `json:"file_path"`
 	FileFormat   string     `json:"file_format"`
 	Status       string     `json:"status"`
 	ErrorMessage string     `json:"error_message"`
 	GeneratedBy  int64      `json:"generated_by"`
 	CreatedAt    time.Time  `json:"created_at"`
 }
