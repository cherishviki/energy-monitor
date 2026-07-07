 package tdengine
 
 import (
 	"database/sql"
 	"fmt"
 )
 
 type ReadingRepo struct {
 	db *sql.DB
 }
 
 func NewReadingRepo(db *sql.DB) *ReadingRepo {
 	return &ReadingRepo{db: db}
 }
 
 type EnergyReading struct {
 	Ts         string  `json:"ts"`
 	DeviceID   int64   `json:"device_id"`
 	EnergyType string  `json:"energy_type"`
 	Value      float64 `json:"value"`
 	Total      float64 `json:"total"`
 }
 
 func (r *ReadingRepo) QueryRecent(deviceID int64, limit int) ([]EnergyReading, error) {
 	rows, err := r.db.Query(fmt.Sprintf("SELECT ts, device_id, energy_type, value, total FROM readings_device_%d ORDER BY ts DESC LIMIT %d", deviceID, limit))
 	if err != nil {
 		return nil, err
 	}
 	defer rows.Close()
 	var readings []EnergyReading
 	for rows.Next() {
 		var rd EnergyReading
 		if err := rows.Scan(&rd.Ts, &rd.DeviceID, &rd.EnergyType, &rd.Value, &rd.Total); err != nil {
 			return nil, err
 		}
 		readings = append(readings, rd)
 	}
 	return readings, nil
 }
 
 func (r *ReadingRepo) QueryByRange(deviceID int64, start, end string) ([]EnergyReading, error) {
 	rows, err := r.db.Query(fmt.Sprintf("SELECT ts, device_id, energy_type, value, total FROM readings_device_%d WHERE ts >= '%s' AND ts <= '%s' ORDER BY ts ASC", deviceID, start, end))
 	if err != nil {
 		return nil, err
 	}
 	defer rows.Close()
 	var readings []EnergyReading
 	for rows.Next() {
 		var rd EnergyReading
 		if err := rows.Scan(&rd.Ts, &rd.DeviceID, &rd.EnergyType, &rd.Value, &rd.Total); err != nil {
 			return nil, err
 		}
 		readings = append(readings, rd)
 	}
 	return readings, nil
 }
