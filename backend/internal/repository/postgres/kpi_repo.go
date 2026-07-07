 package postgres
 
 import (
 	"database/sql"
 	"github.com/energy-monitor/backend/internal/model"
 )
 
 type KpiRepo struct {
 	db *sql.DB
 }
 
 func NewKpiRepo(db *sql.DB) *KpiRepo {
 	return &KpiRepo{db: db}
 }
 
 func (r *KpiRepo) List() ([]model.KpiTarget, error) {
 	rows, err := r.db.Query("SELECT id, line_id, team_id, energy_type_id, target_period, target_value, actual_value, COALESCE(unit,''), created_by, created_at FROM kpi_targets ORDER BY target_period DESC")
 	if err != nil {
 		return nil, err
 	}
 	defer rows.Close()
 	var kpis []model.KpiTarget
 	for rows.Next() {
 		var k model.KpiTarget
 		if err := rows.Scan(&k.ID, &k.LineID, &k.TeamID, &k.EnergyTypeID, &k.TargetPeriod, &k.TargetValue, &k.ActualValue, &k.Unit, &k.CreatedBy, &k.CreatedAt); err != nil {
 			return nil, err
 		}
 		kpis = append(kpis, k)
 	}
 	return kpis, nil
 }
 
 func (r *KpiRepo) Create(k *model.KpiTarget) (int64, error) {
 	var id int64
 	err := r.db.QueryRow("INSERT INTO kpi_targets(line_id, team_id, energy_type_id, target_period, target_value, unit, created_by) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id",
 		k.LineID, k.TeamID, k.EnergyTypeID, k.TargetPeriod, k.TargetValue, k.Unit, k.CreatedBy).Scan(&id)
 	return id, err
 }
