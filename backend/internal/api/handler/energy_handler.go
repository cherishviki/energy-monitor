package handler

import (
	"database/sql"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/energy-monitor/backend/internal/simulator"
	"github.com/energy-monitor/backend/internal/service"
	"github.com/energy-monitor/backend/pkg/response"
)

type EnergyHandler struct {
	svc *service.EnergyService
	db  *sql.DB
}

func NewEnergyHandler(svc *service.EnergyService, db *sql.DB) *EnergyHandler {
	return &EnergyHandler{svc: svc, db: db}
}

func (h *EnergyHandler) Summary(c *gin.Context) {
 	start := c.DefaultQuery("start", "2026-01-01")
 	end := c.DefaultQuery("end", "2026-12-31")
 	summaries, err := h.svc.GetSummary(start, end)
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
 	response.Success(c, summaries)
 }
 
 func (h *EnergyHandler) Types(c *gin.Context) {
 	types, err := h.svc.GetTypes()
 	if err != nil {
 		response.ServerError(c, err.Error())
 		return
 	}
	response.Success(c, types)
}

// Realtime returns the current simulated energy readings
func (h *EnergyHandler) Realtime(c *gin.Context) {
	readings := simulator.GetRealtimeReadings()
	if readings == nil {
		readings = []simulator.EnergyReading{}
	}
	response.Success(c, readings)
}

// Trend returns hourly energy data for the past N hours
func (h *EnergyHandler) Trend(c *gin.Context) {
	hoursStr := c.DefaultQuery("hours", "24")
	hours, _ := strconv.Atoi(hoursStr)
	if hours <= 0 || hours > 168 {
		hours = 24
	}
	typeCode := c.DefaultQuery("type", "")

	var rows *sql.Rows
	var err error
	if typeCode != "" {
		rows, err = h.db.Query(`
			SELECT to_char(date_trunc('hour', mde.reading_time), 'YYYY-MM-DD HH24:MI'),
			       AVG(mde.value)
			FROM manual_data_entries mde
			JOIN energy_types et ON mde.energy_type_id = et.id
			WHERE et.type_code = $1 AND mde.reading_time >= NOW() - ($2 || ' hours')::INTERVAL
			GROUP BY date_trunc('hour', mde.reading_time)
			ORDER BY date_trunc('hour', mde.reading_time)`, typeCode, strconv.Itoa(hours))
	} else {
		rows, err = h.db.Query(`
			SELECT to_char(date_trunc('hour', mde.reading_time), 'YYYY-MM-DD HH24:MI'),
			       AVG(mde.value)
			FROM manual_data_entries mde
			WHERE mde.reading_time >= NOW() - ($1 || ' hours')::INTERVAL
			GROUP BY date_trunc('hour', mde.reading_time)
			ORDER BY date_trunc('hour', mde.reading_time)`, strconv.Itoa(hours))
	}
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	defer rows.Close()

	type TrendPoint struct {
		Time  string  `json:"time"`
		Value float64 `json:"value"`
	}
	var points []TrendPoint
	for rows.Next() {
		var p TrendPoint
		if err := rows.Scan(&p.Time, &p.Value); err != nil {
			continue
		}
		points = append(points, p)
	}
	response.Success(c, points)
}
