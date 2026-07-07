 package postgres
 
 import (
 	"database/sql"
 	"github.com/energy-monitor/backend/internal/model"
 )
 
 type EnergyRepo struct {
 	db *sql.DB
 }
 
 func NewEnergyRepo(db *sql.DB) *EnergyRepo {
 	return &EnergyRepo{db: db}
 }
 
 func (r *EnergyRepo) ListTypes() ([]model.EnergyType, error) {
 	rows, err := r.db.Query("SELECT id, type_code, type_name, unit, COALESCE(price_per_unit,0), COALESCE(carbon_factor,0), COALESCE(description,'') FROM energy_types ORDER BY id")
 	if err != nil {
 		return nil, err
 	}
 	defer rows.Close()
 	var types []model.EnergyType
 	for rows.Next() {
 		var et model.EnergyType
 		if err := rows.Scan(&et.ID, &et.TypeCode, &et.TypeName, &et.Unit, &et.PricePerUnit, &et.CarbonFactor, &et.Description); err != nil {
 			return nil, err
 		}
 		types = append(types, et)
 	}
 	return types, nil
 }
 
 type EnergySummary struct {
 	EnergyType string  `json:"energy_type"`
 	TotalValue float64 `json:"total_value"`
 	Unit       string  `json:"unit"`
 }
 
 func (r *EnergyRepo) GetSummary(start, end string) ([]EnergySummary, error) {
 	rows, err := r.db.Query(`
 		SELECT et.type_code, COALESCE(SUM(CAST(mde.value AS NUMERIC)),0), et.unit
 		FROM manual_data_entries mde JOIN energy_types et ON mde.energy_type_id = et.id
 		WHERE mde.reading_time >= $1 AND mde.reading_time <= $2
 		GROUP BY et.type_code, et.unit`, start, end)
 	if err != nil {
 		return nil, err
 	}
 	defer rows.Close()
 	var summaries []EnergySummary
 	for rows.Next() {
 		var s EnergySummary
 		if err := rows.Scan(&s.EnergyType, &s.TotalValue, &s.Unit); err != nil {
 			return nil, err
 		}
 		summaries = append(summaries, s)
 	}
 	return summaries, nil
 }
 
 func (r *EnergyRepo) SaveManualEntry(e *model.ManualDataEntry) (int64, error) {
 	var id int64
 	err := r.db.QueryRow("INSERT INTO manual_data_entries(device_id, energy_type_id, reading_time, value, entered_by, remark) VALUES($1,$2,$3,$4,$5,$6) RETURNING id",
 		e.DeviceID, e.EnergyTypeID, e.ReadingTime, e.Value, e.EnteredBy, e.Remark).Scan(&id)
 	return id, err
 }
