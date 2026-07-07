 package model
 
 import "time"
 
 type ProductionLine struct {
 	ID          int64     `json:"id"`
 	LineName    string    `json:"line_name"`
 	LineCode    string    `json:"line_code"`
 	Area        string    `json:"area"`
 	Description string    `json:"description"`
 	Status      int       `json:"status"`
 	CreatedAt   time.Time `json:"created_at"`
 }
 
 type Team struct {
 	ID        int64     `json:"id"`
 	TeamName  string    `json:"team_name"`
 	TeamCode  string    `json:"team_code"`
 	LeaderID  int64     `json:"leader_id"`
 	ShiftType string    `json:"shift_type"`
 	CreatedAt time.Time `json:"created_at"`
 }
 
 type LineTeamBind struct {
 	ID            int64  `json:"id"`
 	LineID        int64  `json:"line_id"`
 	TeamID        int64  `json:"team_id"`
 	EffectiveDate string `json:"effective_date"`
 }
