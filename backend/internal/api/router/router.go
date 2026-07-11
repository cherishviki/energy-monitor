package router

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"github.com/energy-monitor/backend/internal/api/handler"
	"github.com/energy-monitor/backend/internal/api/middleware"
	"github.com/energy-monitor/backend/internal/repository/postgres"
	"github.com/energy-monitor/backend/internal/repository/tdengine"
	"github.com/energy-monitor/backend/internal/service"
	"github.com/energy-monitor/backend/pkg/config"
)

func Setup(r *gin.Engine, cfg *config.Config, pgRepo *postgres.AllRepos, tdRepo *tdengine.ReadingRepo, pgDB *sql.DB) {
	middleware.InitJWTSecret(cfg.JWT.Secret)
	r.Use(middleware.CORS())
	r.Use(middleware.RequestLogger())

	authSvc := service.NewAuthService(pgRepo.User, &cfg.JWT)
	deviceSvc := service.NewDeviceService(pgRepo.Device)
	energySvc := service.NewEnergyService(pgRepo.Energy)
	alertSvc := service.NewAlertService(pgRepo.Alert)
	prodSvc := service.NewProductionService(pgRepo.Production)
	kpiSvc := service.NewKpiService(pgRepo.Kpi)
	reportSvc := service.NewReportService(pgRepo.Report)

	authH := handler.NewAuthHandler(authSvc)
	userH := handler.NewUserHandler(pgRepo.User, pgDB)
	deviceH := handler.NewDeviceHandler(deviceSvc)
	energyH := handler.NewEnergyHandler(energySvc, pgDB)
	alertH := handler.NewAlertHandler(alertSvc)
	prodH := handler.NewProductionHandler(prodSvc)
	kpiH := handler.NewKpiHandler(kpiSvc)
 	reportH := handler.NewReportHandler(reportSvc, pgDB)
	aiH := handler.NewAIHandler(pgDB, &cfg.AI)
	_ = tdRepo

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		auth.POST("/login", authH.Login)
		auth.POST("/apply", authH.Apply)
		auth.POST("/refresh", authH.Refresh)

		protected := api.Group("")
		protected.Use(middleware.AuthRequired())
		{
			protected.GET("/auth/profile", authH.Profile)
			protected.PUT("/auth/password", authH.ChangePassword)

			protected.GET("/energy/summary", energyH.Summary)
			protected.GET("/energy/types", energyH.Types)
			protected.GET("/energy/realtime", energyH.Realtime)
			protected.GET("/energy/trend", energyH.Trend)

			protected.GET("/alerts", alertH.ListAlerts)
			protected.GET("/alerts/active", alertH.ListActive)
			protected.PUT("/alerts/:id/confirm", alertH.Confirm)
			protected.PUT("/alerts/:id/resolve", alertH.Resolve)

			protected.GET("/production/lines", prodH.ListLines)
			protected.GET("/production/teams", prodH.ListTeams)

			protected.GET("/kpi", kpiH.List)

			protected.GET("/reports", reportH.List)
			protected.POST("/reports/generate", reportH.Generate)
			protected.GET("/reports/:id/download", reportH.Download)
 			protected.DELETE("/reports/:id", reportH.Delete)

			protected.GET("/ai/anomaly/current", aiH.AnomalyCurrent)
			protected.GET("/ai/efficiency", aiH.EfficiencyScore)
			protected.GET("/ai/forecast", aiH.Forecast)
			protected.GET("/ai/recommend", aiH.RecommendPlan)

			protected.GET("/devices", deviceH.List)
			protected.GET("/devices/:id", deviceH.Get)

			mgr := protected.Group("")
			mgr.Use(middleware.ManagerOrAdmin())
			{
				mgr.POST("/devices", deviceH.Create)
				mgr.PUT("/devices/:id", deviceH.Update)
				mgr.POST("/alerts/rules", alertH.CreateRule)
				mgr.GET("/alerts/rules", alertH.ListRules)
				mgr.POST("/production/lines", prodH.CreateLine)
				mgr.POST("/production/teams", prodH.CreateTeam)
				mgr.POST("/production/bind", prodH.BindLineTeam)
				mgr.POST("/kpi", kpiH.Create)
				mgr.POST("/ai/recommend/plan", aiH.RecommendPlan)
			}

			admin := protected.Group("")
			admin.Use(middleware.AdminRequired())
			{
				admin.GET("/users", userH.List)
				admin.POST("/users", userH.Create)
				admin.DELETE("/users/:id", userH.Delete)
				admin.PUT("/users/:id/role", userH.UpdateRole)
 				admin.PUT("/users/:id/password", userH.ResetPassword)
				admin.DELETE("/devices/:id", deviceH.Delete)
				admin.GET("/users/applications", userH.ListApplications)
				admin.POST("/users/applications/:id/approve", userH.ApproveApplication)
				admin.POST("/users/applications/:id/reject", userH.RejectApplication)
 				admin.DELETE("/users/applications/:id", userH.DeleteApplication)
			}
		}
	}
}
