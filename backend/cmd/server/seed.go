package main

import (
	"database/sql"
	"log"
	"math/rand"
	"time"
)

func seedSampleAlerts(db *sql.DB) {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM alerts").Scan(&count)
	if count > 0 { log.Println("[seed] alerts already exist, skipping"); return }

	ruleRows, err := db.Query("SELECT id FROM alert_rules")
	if err != nil { log.Printf("[seed] query rules: %v", err); return }
	defer ruleRows.Close()
	var ruleIDs []int64
	for ruleRows.Next() {
		var id int64
		ruleRows.Scan(&id)
		ruleIDs = append(ruleIDs, id)
	}
	if len(ruleIDs) == 0 { log.Println("[seed] no rules found, skipping"); return }

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	deviceIDs := []int64{1, 2, 3, 4, 5, 6, 7, 8}
	severities := []string{"info", "warning", "critical"}
	statuses := []string{"unconfirmed", "confirmed", "resolved"}
	energyTypes := []string{`电力`, `水`, `天然气`, `蒸汽`, `压缩空气`}
	messages := []string{
		`消耗异常偏高`, `用量超过阈值`, `流量波动较大`,
		`持续高负荷运行`, `瞬时峰值告警`, `管道压力异常`,
	}

	success := 0
	for i := 0; i < 20; i++ {
		t := time.Now().Add(-time.Duration(rng.Intn(7*24)) * time.Hour)
		deviceID := deviceIDs[rng.Intn(len(deviceIDs))]
		severity := severities[rng.Intn(len(severities))]
		status := statuses[rng.Intn(len(statuses))]
		et := energyTypes[rng.Intn(len(energyTypes))]
		msg := messages[rng.Intn(len(messages))]
		threshold := 100.0 + float64(rng.Intn(400))
		actual := threshold * (0.85 + rng.Float64()*0.4)
		ruleID := ruleIDs[rng.Intn(len(ruleIDs))]

		_, err := db.Exec(
			`INSERT INTO alerts(rule_id, device_id, alert_time, actual_value, threshold_value, status, severity, message)
			 VALUES($1,$2,$3,$4,$5,$6,$7,$8)`,
			ruleID, deviceID, t, actual, threshold, status, severity, et+msg)
		if err != nil {
			log.Printf("[seed] alert insert error: %v", err)
		} else {
			success++
		}
	}
	log.Printf("[seed] created %d sample alerts", success)
}

func seedSampleApplications(db *sql.DB) {
	var pending int
	db.QueryRow("SELECT COUNT(*) FROM account_applications WHERE status='pending'").Scan(&pending)
	if pending > 0 { log.Println("[seed] applications already exist, skipping"); return }

	db.Exec("INSERT INTO account_applications(username, real_name, phone, email, status) VALUES($1,$2,$3,$4,'pending')",
		"zhangwei", `张伟`, "13800138000", "zhangwei@example.com")
	db.Exec("INSERT INTO account_applications(username, real_name, phone, email, status, processed_by, processed_at) VALUES($1,$2,$3,$4,$5,1,NOW())",
		"liming", `李明`, "13900139000", "liming@example.com", "approved")
	db.Exec("INSERT INTO account_applications(username, real_name, phone, email, status, processed_by, processed_at, remark) VALUES($1,$2,$3,$4,$5,1,NOW(),$6)",
		"wangfang", `王芳`, "", "", "rejected", `信息不完整，请补充联系方式`)
	log.Println("[seed] created sample account applications")
}

func seedKPIValues(db *sql.DB) {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM kpi_targets WHERE actual_value IS NOT NULL").Scan(&count)
	if count > 0 { log.Println("[seed] KPI values already exist, skipping"); return }

	db.Exec("UPDATE kpi_targets SET actual_value = ROUND((target_value * (0.82 + random() * 0.35))::numeric, 2) WHERE actual_value IS NULL")
	log.Println("[seed] updated KPI actual values")
}
