 package model
 
 import "time"
 
 type Device struct {
 	ID              int64      `json:"id"`
 	DeviceName      string     `json:"device_name"`
 	DeviceCode      string     `json:"device_code"`
 	EnergyTypeID    int64      `json:"energy_type_id"`
 	LineID          int64      `json:"line_id"`
 	ProtocolType    string     `json:"protocol_type"`
 	ProtocolConfig  string     `json:"protocol_config"`
 	Location        string     `json:"location"`
 	Status          string     `json:"status"`
 	CollectInterval int        `json:"collect_interval"`
 	LastReadingTime *time.Time `json:"last_reading_time"`
 	CreatedAt       time.Time  `json:"created_at"`
 }
