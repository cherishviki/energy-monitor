package simulator

import (
	"database/sql"
	"fmt"
	"log"
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/energy-monitor/backend/pkg/logger"
)

// EnergyReading represents a real-time reading for an energy type
type EnergyReading struct {
	EnergyType string  `json:"energy_type"`
	TypeName   string  `json:"type_name"`
	Unit       string  `json:"unit"`
	Current    float64 `json:"current"`       // current reading (instant)
	Total      float64 `json:"total"`         // accumulated today
	Avg        float64 `json:"average"`       // rolling 1h average
	Min        float64 `json:"min"`           // today's min
	Max        float64 `json:"max"`           // today's max
	Trend      string  `json:"trend"`         // "up", "down", "stable"
	UpdatedAt  string  `json:"updated_at"`
}

// SimulationState holds all current simulated data
type SimulationState struct {
	mu       sync.RWMutex
	Readings map[string]*EnergyReading
	Alerts   []SimulatedAlert
}

// SimulatedAlert represents a generated alert
type SimulatedAlert struct {
	ID         int64   `json:"id"`
	DeviceID   int64   `json:"device_id"`
	Message    string  `json:"message"`
	Severity   string  `json:"severity"`
	Actual     float64 `json:"actual_value"`
	Threshold  float64 `json:"threshold_value"`
	AlertTime  string  `json:"alert_time"`
	Status     string  `json:"status"`
}

var (
	State = &SimulationState{
		Readings: make(map[string]*EnergyReading),
	}
	alertCounter int64
)

// energy type configurations
type energyConfig struct {
	typeCode  string
	typeName  string
	unit      string
	baseLoad  float64 // base load per device at noon
	peakMul   float64 // multiplier during peak hours (8-12, 14-17)
	valleyMul float64 // multiplier during valley hours (23-6)
}

var energyConfigs = []energyConfig{
	{typeCode: "electricity", typeName: "电力", unit: "kWh", baseLoad: 280, peakMul: 1.4, valleyMul: 0.5},
	{typeCode: "water", typeName: "水", unit: "t", baseLoad: 45, peakMul: 1.3, valleyMul: 0.3},
	{typeCode: "gas", typeName: "天然气", unit: "m³", baseLoad: 120, peakMul: 1.35, valleyMul: 0.4},
	{typeCode: "steam", typeName: "蒸汽", unit: "t", baseLoad: 18, peakMul: 1.5, valleyMul: 0.2},
	{typeCode: "air", typeName: "压缩空气", unit: "m³", baseLoad: 85, peakMul: 1.25, valleyMul: 0.45},
}

// Start begins the simulation loop
func Start(db *sql.DB) {
	log.Println("[simulator] starting energy data simulator")

	// Initialize readings
	for _, cfg := range energyConfigs {
		State.Readings[cfg.typeCode] = &EnergyReading{
			EnergyType: cfg.typeCode,
			TypeName:   cfg.typeName,
			Unit:       cfg.unit,
			Current:    0,
			Total:      0,
		}
	}

	// Generate historical data for the past 7 days (one reading per hour)
	log.Println("[simulator] generating historical data for past 7 days...")
	generateHistoricalData(db)

	// Start live simulation loop
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			simulateTick(db)
		}
	}()

	log.Println("[simulator] running (tick every 30s)")
}

// simulateTick generates one round of readings
func simulateTick(db *sql.DB) {
	now := time.Now()
	hourFactor := getHourFactor(now)
	noise := 1.0 + (rand.Float64()-0.5)*0.12 // ±6% noise

	State.mu.Lock()
	defer State.mu.Unlock()

	for _, cfg := range energyConfigs {
		r := State.Readings[cfg.typeCode]
		if r == nil {
			continue
		}

		// Device count per energy type
		deviceCount := getDeviceCount(cfg.typeCode)

		// Calculate current value
		current := cfg.baseLoad * float64(deviceCount) * hourFactor * noise

	// Occasional anomaly (5% chance)
	if rand.Float64() < 0.005 {
		spike := 1.5 + rand.Float64()*1.0
		current *= spike

		// Random offset (0-30s) to spread alert timestamps across the tick interval
		randomOffset := time.Duration(rand.Intn(30)) * time.Second
		alertTime := now.Add(-randomOffset)

		// Generate alert
		alertThreshold := cfg.baseLoad * float64(deviceCount) * 1.8
		alertCounter++
			alert := SimulatedAlert{
				ID:        alertCounter,
				DeviceID:  int64(rand.Intn(8) + 1),
		Message:   cfg.typeName + "消耗异常偏高（" + formatFloat(current) + cfg.unit + "）",
		Severity:  randomSeverity(),
		Actual:    math.Round(current*100) / 100,
		Threshold: math.Round(alertThreshold*100) / 100,
		AlertTime: alertTime.Format("2006-01-02 15:04:05"),
		Status:    "unconfirmed",
	}
			State.Alerts = append([]SimulatedAlert{alert}, State.Alerts...)
			if len(State.Alerts) > 50 {
				State.Alerts = State.Alerts[:50]
			}

			// Also write alert to database
			if db != nil {
				var ruleID int64
				err := db.QueryRow("SELECT id FROM alert_rules WHERE device_id = $1 ORDER BY id LIMIT 1", alert.DeviceID).Scan(&ruleID)
				if err != nil {
					// Fallback: get any rule
					err = db.QueryRow("SELECT id FROM alert_rules ORDER BY id LIMIT 1").Scan(&ruleID)
					if err != nil {
						ruleID = 1 // last resort fallback
					}
				}
			_, err = db.Exec(
				`INSERT INTO alerts (rule_id, device_id, alert_time, actual_value, threshold_value, status, severity, message)
				 VALUES($1,$2,$3,$4,$5,$6,$7,$8)`,
				ruleID, alert.DeviceID, alertTime, alert.Actual, alert.Threshold, "unconfirmed", alert.Severity, alert.Message)
			if err != nil {
					logger.Error.Printf("[simulator] db alert insert: %v", err)
				}
			}
		}

		// Determine trend
		trend := "stable"
		if current > r.Current*1.03 {
			trend = "up"
		} else if current < r.Current*0.97 {
			trend = "down"
		}

		r.Current = math.Round(current*100) / 100
		r.Total += r.Current * (30.0 / 3600.0) // accumulate over 30s interval
		r.Avg = (r.Avg*0.7 + r.Current*0.3) // rolling average
		r.Avg = math.Round(r.Avg*100) / 100
		if r.Min == 0 || r.Current < r.Min {
			r.Min = r.Current
		}
		if r.Current > r.Max {
			r.Max = r.Current
		}
		r.Trend = trend
		r.UpdatedAt = now.Format("2006-01-02 15:04:05")
	}

	// Write reading to database
	if db != nil {
		for _, cfg := range energyConfigs {
			r := State.Readings[cfg.typeCode]
			if r == nil {
				continue
			}
			_, err := db.Exec(
				`INSERT INTO manual_data_entries (device_id, energy_type_id, reading_time, value, entered_by, remark)
				 VALUES($1,$2,NOW(),$3,1,'simulator')`,
				getDeviceID(cfg.typeCode), getEnergyTypeID(cfg.typeCode), r.Current)
			if err != nil {
				logger.Error.Printf("[simulator] db insert: %v", err)
			}
		}
	}
}

// generateHistoricalData fills the past 7 days with hourly data
func generateHistoricalData(db *sql.DB) {
	now := time.Now()
	for i := 0; i < 7*24; i++ {
		t := now.Add(-time.Duration(7*24-i) * time.Hour)
		hourFactor := getHourFactor(t)
		noise := 1.0 + (rand.Float64()-0.5)*0.15

		for _, cfg := range energyConfigs {
			deviceCount := getDeviceCount(cfg.typeCode)
			value := cfg.baseLoad * float64(deviceCount) * hourFactor * noise
			value = math.Round(value*100) / 100

			if db != nil {
				db.Exec(
					`INSERT INTO manual_data_entries (device_id, energy_type_id, reading_time, value, entered_by, remark)
					 VALUES($1,$2,$3,$4,1,'history')`,
					getDeviceID(cfg.typeCode), getEnergyTypeID(cfg.typeCode), t, value)
			}
		}
	}
}

// getHourFactor returns a time-of-day multiplier
func getHourFactor(t time.Time) float64 {
	h := t.Hour()
	switch {
	case h >= 8 && h < 12:
		return 1.3 + rand.Float64()*0.15 // morning peak
	case h >= 13 && h < 17:
		return 1.2 + rand.Float64()*0.1 // afternoon peak
	case h >= 6 && h < 8:
		return 0.8 + rand.Float64()*0.1 // ramp up
	case h >= 17 && h < 22:
		return 0.7 + rand.Float64()*0.1 // evening
	default:
		return 0.4 + rand.Float64()*0.1 // night valley
	}
}

// GetRealtimeReadings returns current readings as a slice
func GetRealtimeReadings() []EnergyReading {
	State.mu.RLock()
	defer State.mu.RUnlock()

	result := make([]EnergyReading, 0, len(State.Readings))
	for _, r := range State.Readings {
		result = append(result, *r)
	}
	return result
}

// GetActiveAlerts returns active simulated alerts
func GetActiveAlerts() []SimulatedAlert {
	State.mu.RLock()
	defer State.mu.RUnlock()

	var active []SimulatedAlert
	for _, a := range State.Alerts {
		if a.Status == "unconfirmed" {
			active = append(active, a)
		}
		if len(active) >= 10 {
			break
		}
	}
	return active
}

// GetEnergySummary returns the accumulated totals per energy type
func GetEnergySummary() []EnergyReading {
	State.mu.RLock()
	defer State.mu.RUnlock()

	result := make([]EnergyReading, 0, len(State.Readings))
	for _, r := range State.Readings {
		result = append(result, *r)
	}
	return result
}

// helpers
func getDeviceCount(typeCode string) int {
	switch typeCode {
	case "electricity":
		return 4 // devices on lines A, B, C, D
	case "water":
		return 1
	case "gas":
		return 1
	case "steam":
		return 1
	case "air":
		return 1
	default:
		return 1
	}
}

func getDeviceID(typeCode string) int64 {
	switch typeCode {
	case "electricity":
		return 1
	case "water":
		return 2
	case "gas":
		return 4
	case "steam":
		return 5
	case "air":
		return 8
	default:
		return 1
	}
}

func getEnergyTypeID(typeCode string) int64 {
	switch typeCode {
	case "electricity":
		return 1
	case "water":
		return 2
	case "gas":
		return 3
	case "steam":
		return 4
	case "air":
		return 5
	default:
		return 1
	}
}

func randomSeverity() string {
	r := rand.Float64()
	if r < 0.17 {
		return "critical"
	} else if r < 0.48 {
		return "warning"
	}
	return "info"
}

func formatFloat(v float64) string {
	return fmt.Sprintf("%.1f", v)
}
