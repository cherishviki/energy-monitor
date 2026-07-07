 package model
 
 import "time"
 
 type KpiTarget struct {
 	ID           int64     `json:"id"`
 	LineID       *int64    `json:"line_id,omitempty"`
 	TeamID       *int64    `json:"team_id,omitempty"`
 	EnergyTypeID *int64    `json:"energy_type_id,omitempty"`
 	TargetPeriod string    `json:"target_period"`
 	TargetValue  float64   `json:"target_value"`
 	ActualValue  *float64  `json:"actual_value,omitempty"`
 	Unit         string    `json:"unit"`
 	CreatedBy    int64     `json:"created_by"`
 	CreatedAt    time.Time `json:"created_at"`
 }
