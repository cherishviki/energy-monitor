package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/energy-monitor/backend/internal/api/router"
	"github.com/energy-monitor/backend/internal/simulator"
	"github.com/energy-monitor/backend/migrations"
	database "github.com/energy-monitor/backend/pkg/database"

	"github.com/energy-monitor/backend/internal/repository/postgres"
	"github.com/energy-monitor/backend/internal/repository/tdengine"
	"github.com/energy-monitor/backend/pkg/config"
	"github.com/energy-monitor/backend/pkg/redis"
)

func main() {
	cfgPath := "config/config.yaml"
	if env := os.Getenv("CONFIG_PATH"); env != "" {
		cfgPath = env
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	pgDB, err := database.NewPostgres(&cfg.Database)
	if err != nil {
		log.Printf("WARNING: PostgreSQL not available: %v", err)
		pgDB = nil
	}

	if pgDB != nil {
		if err := database.RunMigrations(pgDB, migrations.Files); err != nil {
			log.Fatalf("migration failed: %v", err)
		}
	} else {
		log.Println("WARNING: skipping migrations because DB is nil")
	}

	if pgDB != nil {
		simulator.Start(pgDB)

		seedReferenceData(pgDB)
		seedSampleAlerts(pgDB)
		seedSampleApplications(pgDB)
	}

	rdb, err := redis.NewRedis(&cfg.Redis)
	if err != nil {
		log.Printf("WARNING: Redis not available: %v", err)
	}
	_ = rdb

	var tdRepo *tdengine.ReadingRepo
	_ = tdRepo

	pgRepo := postgres.NewAllRepos(pgDB)

	r := gin.Default()
	router.Setup(r, cfg, pgRepo, tdRepo, pgDB)

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

// seedReferenceData populates the database with demo reference data
func seedReferenceData(db *sql.DB) {
	type richUser struct{ username, password, realName string; roleID int64 }
	type seedLine struct{ name, code, area, desc string }
	type seedTeam struct{ name, code, shift string }
	type seedDevice struct{ name, code string; energyTypeID, lineID int64 }

	users := []richUser{
		{"manager", "manager123", "运营管理员", 2},
		{"operator", "operator123", "操作员", 3},
		{"viewer", "viewer123", "观察员", 4},
	}
	lines := []seedLine{
		{"合成氨产线A", "LINE-A", "一车间", "合成氨生产线A线，年产能30万吨"},
		{"合成氨产线B", "LINE-B", "一车间", "合成氨生产线B线，年产能25万吨"},
		{"尿素产线C", "LINE-C", "二车间", "尿素生产线C线，年产能40万吨"},
		{"甲醇产线D", "LINE-D", "三车间", "甲醇生产线D线，年产能15万吨"},
	}
	teams := []seedTeam{
		{"甲班", "TEAM-A", "三班倒"},
		{"乙班", "TEAM-B", "三班倒"},
		{"丙班", "TEAM-C", "三班倒"},
		{"丁班", "TEAM-D", "三班倒"},
	}
	devices := []seedDevice{
		{"A线电力监测仪", "D-EL-A-001", 1, 1},
		{"A线水表", "D-WT-A-001", 2, 1},
		{"B线电力监测仪", "D-EL-B-001", 1, 2},
		{"B线天然气表", "D-GS-B-001", 3, 2},
		{"C线蒸汽流量计", "D-ST-C-001", 4, 3},
		{"C线电力监测仪", "D-EL-C-001", 1, 3},
		{"D线电力监测仪", "D-EL-D-001", 1, 4},
		{"D线压缩空气表", "D-AR-D-001", 5, 4},
	}

	// Seed users
	for _, u := range users {
		var exists int
		db.QueryRow("SELECT COUNT(*) FROM users WHERE username=$1", u.username).Scan(&exists)
		if exists > 0 { continue }
		hash, _ := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		db.Exec("INSERT INTO users(username, password_hash, role_id, real_name, status) VALUES($1,$2,$3,$4,1)",
			u.username, string(hash), u.roleID, u.realName)
		log.Printf("[seed] created user: %s", u.username)
	}

	// Seed production lines
	for _, l := range lines {
		var exists int
		db.QueryRow("SELECT COUNT(*) FROM production_lines WHERE line_code=$1", l.code).Scan(&exists)
		if exists > 0 { continue }
		db.Exec("INSERT INTO production_lines(line_name,line_code,area,description,status) VALUES($1,$2,$3,$4,1)",
			l.name, l.code, l.area, l.desc)
		log.Printf("[seed] created line: %s", l.name)
	}

	// Seed teams
	for _, t := range teams {
		var exists int
		db.QueryRow("SELECT COUNT(*) FROM teams WHERE team_code=$1", t.code).Scan(&exists)
		if exists > 0 { continue }
		db.Exec("INSERT INTO teams(team_name,team_code,leader_id,shift_type) VALUES($1,$2,1,$3)",
			t.name, t.code, t.shift)
		log.Printf("[seed] created team: %s", t.name)
	}

	// Seed line-team binds
	for li := 1; li <= 4; li++ {
		for ti := 1; ti <= 4; ti++ {
			var exists int
			db.QueryRow("SELECT COUNT(*) FROM line_team_bind WHERE line_id=$1 AND team_id=$2", int64(li), int64(ti)).Scan(&exists)
			if exists > 0 { continue }
			db.Exec("INSERT INTO line_team_bind(line_id,team_id,effective_date) VALUES($1,$2,'2026-01-01')",
				int64(li), int64(ti))
		}
	}
	log.Println("[seed] created line-team binds")

	// Seed devices
	for _, d := range devices {
		var exists int
		db.QueryRow("SELECT COUNT(*) FROM devices WHERE device_code=$1", d.code).Scan(&exists)
		if exists > 0 { continue }
		db.Exec("INSERT INTO devices(device_name,device_code,energy_type_id,line_id,protocol_type,location,status,collect_interval) VALUES($1,$2,$3,$4,'modbus','','online',30)",
			d.name, d.code, d.energyTypeID, d.lineID)
		log.Printf("[seed] created device: %s", d.name)
	}

	// Seed alert rules
	var ruleCount int
	db.QueryRow("SELECT COUNT(*) FROM alert_rules").Scan(&ruleCount)
	if ruleCount == 0 {
		rules := []struct{ name string; deviceID int64; threshold float64; severity string }{
			{"电力消耗过高告警", 1, 500, "critical"},
			{"水消耗异常告警", 2, 100, "warning"},
			{"天然气流量告警", 4, 300, "warning"},
			{"蒸汽压力告警", 5, 50, "critical"},
			{"压缩空气泄漏告警", 8, 200, "warning"},
		}
		for _, r := range rules {
			db.Exec("INSERT INTO alert_rules(rule_name,device_id,alert_type,condition,threshold_value,severity,enabled,cooldown_minutes) VALUES($1,$2,'threshold','\"gt\"'::jsonb,$3,$4,true,30)",
				r.name, r.deviceID, r.threshold, r.severity)
		}
		log.Println("[seed] created alert rules")
	}


	log.Println("[seed] reference data seeding complete")
}

