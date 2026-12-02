 package model
 
 import "time"
 
 type AlertRule struct {
 	ID              int64     `json:"id"`
 	RuleName        string    `json:"rule_name"`
 	DeviceID        *int64    `json:"device_id,omitempty"`
 	EnergyTypeID    *int64    `json:"energy_type_id,omitempty"`
 	AlertType       string    `json:"alert_type"`
 	Condition       string    `json:"condition"`
 	Severity        string    `json:"severity"`
 	Enabled         bool      `json:"enabled"`
 	NotifyChannels  string    `json:"notify_channels"`
 	CooldownMinutes int       `json:"cooldown_minutes"`
 	CreatedAt       time.Time `json:"created_at"`
 }
 
type Alert struct {
	ID             int64      `json:"id"`
	RuleID         int64      `json:"rule_id"`
	DeviceID       int64      `json:"device_id"`
	AlertTime      time.Time  `json:"alert_time"`
	ActualValue    float64    `json:"actual_value"`
	ThresholdValue float64    `json:"threshold_value"`
	Message        string     `json:"message"`
	Status         string     `json:"status"`
	Severity        string     `json:"severity"`
	ConfirmedBy    *int64     `json:"confirmed_by,omitempty"`
	ConfirmedAt    *time.Time `json:"confirmed_at,omitempty"`
	ResolvedBy     *int64     `json:"resolved_by,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	ResolutionNote string     `json:"resolution_note"`
}
