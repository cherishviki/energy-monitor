 package postgres
 
 import (
 	"database/sql"
 	"github.com/energy-monitor/backend/internal/model"
 )
 
 type ProductionRepo struct {
 	db *sql.DB
 }
 
 func NewProductionRepo(db *sql.DB) *ProductionRepo {
 	return &ProductionRepo{db: db}
 }
 
 func (r *ProductionRepo) ListLines() ([]model.ProductionLine, error) {
 	rows, err := r.db.Query("SELECT id, line_name, line_code, COALESCE(area,''), COALESCE(description,''), status, created_at FROM production_lines ORDER BY id")
 	if err != nil {
 		return nil, err
 	}
 	defer rows.Close()
 	var lines []model.ProductionLine
 	for rows.Next() {
 		var l model.ProductionLine
 		if err := rows.Scan(&l.ID, &l.LineName, &l.LineCode, &l.Area, &l.Description, &l.Status, &l.CreatedAt); err != nil {
 			return nil, err
 		}
 		lines = append(lines, l)
 	}
 	return lines, nil
 }
 
 func (r *ProductionRepo) CreateLine(l *model.ProductionLine) (int64, error) {
 	var id int64
 	err := r.db.QueryRow("INSERT INTO production_lines(line_name, line_code, area, description) VALUES($1,$2,$3,$4) RETURNING id",
 		l.LineName, l.LineCode, l.Area, l.Description).Scan(&id)
 	return id, err
 }
 
 func (r *ProductionRepo) ListTeams() ([]model.Team, error) {
 	rows, err := r.db.Query("SELECT id, team_name, team_code, leader_id, COALESCE(shift_type,''), created_at FROM teams ORDER BY id")
 	if err != nil {
 		return nil, err
 	}
 	defer rows.Close()
 	var teams []model.Team
 	for rows.Next() {
 		var t model.Team
 		if err := rows.Scan(&t.ID, &t.TeamName, &t.TeamCode, &t.LeaderID, &t.ShiftType, &t.CreatedAt); err != nil {
 			return nil, err
 		}
 		teams = append(teams, t)
 	}
 	return teams, nil
 }
 
 func (r *ProductionRepo) CreateTeam(t *model.Team) (int64, error) {
 	var id int64
 	err := r.db.QueryRow("INSERT INTO teams(team_name, team_code, leader_id, shift_type) VALUES($1,$2,$3,$4) RETURNING id",
 		t.TeamName, t.TeamCode, t.LeaderID, t.ShiftType).Scan(&id)
 	return id, err
 }
 
 func (r *ProductionRepo) BindLineTeam(lineID, teamID int64, date string) error {
 	_, err := r.db.Exec("INSERT INTO line_team_bind(line_id, team_id, effective_date) VALUES($1,$2,$3)", lineID, teamID, date)
 	return err
 }
