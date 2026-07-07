 package router
 
 import (
 	"github.com/gin-gonic/gin"
 
 	"github.com/energy-monitor/backend/internal/api/handler"
 	"github.com/energy-monitor/backend/internal/api/middleware"
 	"github.com/energy-monitor/backend/internal/repository/postgres"
 	"github.com/energy-monitor/backend/internal/repository/tdengine"
 	"github.com/energy-monitor/backend/internal/service"
 	"github.com/energy-monitor/backend/pkg/config"
 )
 
 func Setup(r *gin.Engine, cfg *config.Config, pgRepo *postgres.AllRepos, tdRepo *tdengine.ReadingRepo) {
 	// Init middleware
 	middleware.InitJWTSecret(cfg.JWT.Secret)
 	r.Use(middleware.CORS())
 	r.Use(middleware.RequestLogger())
 
 	// Init services
 	authSvc := service.NewAuthService(pgRepo.User, &cfg.JWT)
 	deviceSvc := service.NewDeviceService(pgRepo.Device)
 	energySvc := service.NewEnergyService(pgRepo.Energy)
 	alertSvc := service.NewAlertService(pgRepo.Alert)
 	prodSvc := service.NewProductionService(pgRepo.Production)
 	kpiSvc := service.NewKpiService(pgRepo.Kpi)
 	reportSvc := service.NewReportService(pgRepo.Report)
 
 	// Init handlers
 	authH := handler.NewAuthHandler(authSvc)
 	userH := handler.NewUserHandler(pgRepo.User)
 	deviceH := handler.NewDeviceHandler(deviceSvc)
 	energyH := handler.NewEnergyHandler(energySvc)
 	alertH := handler.NewAlertHandler(alertSvc)
 	prodH := handler.NewProductionHandler(prodSvc)
 	kpiH := handler.NewKpiHandler(kpiSvc)
 	reportH := handler.NewReportHandler(reportSvc)
 	aiH := handler.NewAIHandler()
 	_ = tdRepo
 
 	api := r.Group("/api/v1")
 	{
 		// Auth - public
 		auth := api.Group("/auth")
 		auth.POST("/login", authH.Login)
 		auth.POST("/refresh", authH.Login)
 
 		// Authenticated routes
 		protected := api.Group("")
 		protected.Use(middleware.AuthRequired())
 		{
 			protected.GET("/auth/profile", authH.Profile)
 			protected.PUT("/auth/password", authH.ChangePassword)
 
 			// Energy
 			protected.GET("/energy/summary", energyH.Summary)
 			protected.GET("/energy/types", energyH.Types)
 
 			// Alerts
 			protected.GET("/alerts", alertH.ListAlerts)
 			protected.GET("/alerts/active", alertH.ListActive)
 			protected.PUT("/alerts/:id/confirm", alertH.Confirm)
 			protected.PUT("/alerts/:id/resolve", alertH.Resolve)
 
 			// Production
 			protected.GET("/production/lines", prodH.ListLines)
 			protected.GET("/production/teams", prodH.ListTeams)
 
 			// KPI
 			protected.GET("/kpi", kpiH.List)
 
 			// Reports
 			protected.GET("/reports", reportH.List)
 			protected.POST("/reports/generate", reportH.Generate)
 
 			// AI
 			protected.GET("/ai/anomaly/current", aiH.AnomalyCurrent)
 			protected.GET("/ai/schedule/result/:task_id", aiH.ScheduleOptimize)
 			protected.GET("/ai/recommend/cases", aiH.RecommendPlan)
 
 			// Devices
 			protected.GET("/devices", deviceH.List)
 			protected.GET("/devices/:id", deviceH.Get)
 
 			// Manager or Admin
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
 				mgr.POST("/ai/schedule/optimize", aiH.ScheduleOptimize)
 				mgr.POST("/ai/recommend/plan", aiH.RecommendPlan)
 			}
 
 			// Admin only
 			admin := protected.Group("")
 			admin.Use(middleware.AdminRequired())
 			{
 				admin.GET("/users", userH.List)
 				admin.DELETE("/users/:id", userH.Delete)
 				admin.DELETE("/devices/:id", deviceH.Delete)
 			}
 		}
 	}
 }
