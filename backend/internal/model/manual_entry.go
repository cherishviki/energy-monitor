 package model
 
 import "time"
 
 type ManualDataEntry struct {
 	ID           int64     `json:"id"`
 	DeviceID     int64     `json:"device_id"`
 	EnergyTypeID int64     `json:"energy_type_id"`
 	ReadingTime  time.Time `json:"reading_time"`
 	Value        float64   `json:"value"`
 	EnteredBy    int64     `json:"entered_by"`
 	Remark       string    `json:"remark"`
 	CreatedAt    time.Time `json:"created_at"`
 }
