 package postgres
 
import (
	"database/sql"
	"fmt"
	"strings"
	"github.com/energy-monitor/backend/internal/model"
)
 
 type AlertRepo struct {
 	db *sql.DB
 }
 
 func NewAlertRepo(db *sql.DB) *AlertRepo {
 	return &AlertRepo{db: db}
 }
 
 func (r *AlertRepo) ListRules(page, pageSize int) ([]model.AlertRule, int, error) {
 	var total int
 	r.db.QueryRow("SELECT COUNT(*) FROM alert_rules").Scan(&total)
 	offset := (page - 1) * pageSize
	rows, err := r.db.Query("SELECT id, rule_name, device_id, energy_type_id, alert_type, condition, severity, enabled, COALESCE(notify_channels,'[]'), cooldown_minutes, created_at FROM alert_rules ORDER BY id LIMIT $1 OFFSET $2", pageSize, offset)
 	if err != nil {
 		return nil, 0, err
 	}
 	defer rows.Close()
 	var rules []model.AlertRule
 	for rows.Next() {
 		var rule model.AlertRule
 		if err := rows.Scan(&rule.ID, &rule.RuleName, &rule.DeviceID, &rule.EnergyTypeID, &rule.AlertType, &rule.Condition, &rule.Severity, &rule.Enabled, &rule.NotifyChannels, &rule.CooldownMinutes, &rule.CreatedAt); err != nil {
 			return nil, 0, err
 		}
 		rules = append(rules, rule)
 	}
 	return rules, total, nil
 }
 
func (r *AlertRepo) ListAlerts(page, pageSize int, severity, startDate, endDate string) ([]model.Alert, int, error) {
	var total int

	// Build dynamic WHERE clause
	var conditions []string
	var args []interface{}

	argIdx := 0
	if severity != "" {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("severity = $%d", argIdx))
		args = append(args, severity)
	}
	if startDate != "" {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("alert_time >= $%d", argIdx))
		args = append(args, startDate)
	}
	if endDate != "" {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("alert_time <= $%d", argIdx))
		args = append(args, endDate)
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	r.db.QueryRow("SELECT COUNT(*) FROM alerts"+where, args...).Scan(&total)

	offset := (page - 1) * pageSize

	argIdx++
	limitArg := argIdx
	argIdx++
	offsetArg := argIdx
	args = append(args, pageSize, offset)

	dataQuery := fmt.Sprintf("SELECT id, rule_id, device_id, alert_time, actual_value, threshold_value, COALESCE(message,''), status, severity, confirmed_by, confirmed_at, resolved_by, resolved_at, COALESCE(resolution_note,'') FROM alerts%s ORDER BY CASE WHEN status='unconfirmed' THEN 0 WHEN status='confirmed' THEN 1 ELSE 2 END, alert_time DESC LIMIT $%d OFFSET $%d", where, limitArg, offsetArg)

	rows, err := r.db.Query(dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var alerts []model.Alert
	for rows.Next() {
		var a model.Alert
		if err := rows.Scan(&a.ID, &a.RuleID, &a.DeviceID, &a.AlertTime, &a.ActualValue, &a.ThresholdValue, &a.Message, &a.Status, &a.Severity, &a.ConfirmedBy, &a.ConfirmedAt, &a.ResolvedBy, &a.ResolvedAt, &a.ResolutionNote); err != nil {
			return nil, 0, err
		}
		alerts = append(alerts, a)
 	}
	return alerts, total, nil
}

func (r *AlertRepo) CountActiveAlerts() (int, error) {
	var total int
	err := r.db.QueryRow("SELECT COUNT(*) FROM alerts WHERE status IN ('unconfirmed', 'confirmed')").Scan(&total)
	return total, err
}

func (r *AlertRepo) CountBySeverity() (map[string]int, error) {
	rows, err := r.db.Query("SELECT severity, COUNT(*) FROM alerts GROUP BY severity")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{"critical": 0, "warning": 0, "info": 0}
	for rows.Next() {
		var sev string
		var cnt int
		if err := rows.Scan(&sev, &cnt); err != nil {
			return nil, err
		}
		counts[sev] = cnt
	}
	return counts, nil
}

func (r *AlertRepo) ListActiveAlerts(limit int) ([]model.Alert, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.Query("SELECT id, rule_id, device_id, alert_time, actual_value, threshold_value, COALESCE(message,''), status, severity, COALESCE(confirmed_by,0), confirmed_at, COALESCE(resolved_by,0), resolved_at, COALESCE(resolution_note,'') FROM alerts WHERE status IN ('unconfirmed', 'confirmed') ORDER BY alert_time DESC LIMIT $1", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var alerts []model.Alert
	for rows.Next() {
		var a model.Alert
		if err := rows.Scan(&a.ID, &a.RuleID, &a.DeviceID, &a.AlertTime, &a.ActualValue, &a.ThresholdValue, &a.Message, &a.Status, &a.Severity, &a.ConfirmedBy, &a.ConfirmedAt, &a.ResolvedBy, &a.ResolvedAt, &a.ResolutionNote); err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}
	return alerts, nil
}

func (r *AlertRepo) CreateRule(rule *model.AlertRule) (int64, error) {
 	var id int64
 	err := r.db.QueryRow("INSERT INTO alert_rules(rule_name, device_id, energy_type_id, alert_type, condition, severity, enabled, notify_channels, cooldown_minutes) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id",
 		rule.RuleName, rule.DeviceID, rule.EnergyTypeID, rule.AlertType, rule.Condition, rule.Severity, rule.Enabled, rule.NotifyChannels, rule.CooldownMinutes).Scan(&id)
 	return id, err
 }
 
func (r *AlertRepo) ConfirmAlert(id int64, userID int64) error {
	_, err := r.db.Exec("UPDATE alerts SET status='confirmed', confirmed_by=$1, confirmed_at=NOW() WHERE id=$2", userID, id)
	return err
}

func (r *AlertRepo) ResolveAlert(id int64, userID int64, note string) error {
	_, err := r.db.Exec("UPDATE alerts SET status='resolved', resolved_by=$1, resolved_at=NOW(), resolution_note=$2 WHERE id=$3", userID, note, id)
	return err
}
