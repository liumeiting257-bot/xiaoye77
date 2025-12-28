package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"saas-backend-gin/handlers"
	"saas-backend-gin/middleware"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()

	// CORS middleware
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	// API group
	api := r.Group("/api")

	// Public routes
	api.POST("/register", handlers.Register)
	api.POST("/login", handlers.Login)
	api.POST("/auth/refresh", handlers.RefreshToken)
	api.POST("/auth/logout", handlers.Logout)
	api.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Test routes - 临时测试接口(无需认证)
	api.POST("/test/bind-wechat/:userId", handlers.BindWechatByUserID)
	api.GET("/test/wechat-binding/:userId", handlers.GetWechatBindingByUserID)
	api.POST("/test/bind-wechat-by-username", handlers.BindWechatByUsername)
	api.GET("/test/wechat-binding-by-username/:username", handlers.GetWechatBindingByUsername)

	// Protected routes
	auth := api.Group("/")
	auth.Use(middleware.AuthMiddleware())
	{
		// User routes
		auth.GET("/profile", handlers.GetProfile)
		auth.PUT("/profile", handlers.UpdateProfile)
		auth.GET("/users/:id", handlers.GetUserByID)
		auth.DELETE("/users/:id", handlers.DeleteUser)
		auth.PUT("/profile/config", handlers.UpdateUserConfig)

		// Schedule routes
		scheduleHandler := handlers.NewScheduleHandler()
		auth.POST("/schedules", scheduleHandler.CreateSchedule)
		auth.GET("/schedules", scheduleHandler.GetSchedules)
		auth.GET("/schedules/count", scheduleHandler.GetScheduleCount)
		auth.GET("/schedules/templates", scheduleHandler.GetRecurrenceTemplates) // 新增：获取所有模板
		auth.GET("/schedules/reminders", scheduleHandler.GetUserReminders)
		auth.PUT("/schedules/series/:parentId", scheduleHandler.UpdateRecurrenceSeries)    // 新增：修改系列模板
		auth.DELETE("/schedules/series/:parentId", scheduleHandler.DeleteRecurrenceSeries) // 新增：删除系列
		auth.GET("/schedules/:id", scheduleHandler.GetScheduleByID)
		auth.PUT("/schedules/:id", scheduleHandler.UpdateSchedule)
		auth.DELETE("/schedules/:id", scheduleHandler.DeleteSchedule)

		// Webhook routes
		webhookHandler := handlers.NewWebhookHandler()
		auth.POST("/webhooks", webhookHandler.CreateWebhookConfig)
		auth.GET("/webhooks", webhookHandler.GetWebhookConfigs)
		auth.PUT("/webhooks/:id", webhookHandler.UpdateWebhookConfig)
		auth.DELETE("/webhooks/:id", webhookHandler.DeleteWebhookConfig)

		// Conversation routes
		conversationHandler := handlers.NewConversationHandler()
		auth.POST("/conversations", conversationHandler.CreateConversation)
		auth.POST("/conversations/generate-title", conversationHandler.GenerateTitle)
		auth.GET("/conversations", conversationHandler.GetConversations)
		auth.GET("/conversations/search", conversationHandler.SearchConversations)
		auth.GET("/conversations/:id", conversationHandler.GetConversationByID)
		auth.PUT("/conversations/:id/title", conversationHandler.UpdateConversationTitle)
		auth.POST("/conversations/:id/messages", conversationHandler.AddMessage)
		auth.POST("/conversations/:id/messages/stream", conversationHandler.AddMessageStream)
		auth.DELETE("/conversations/:id", conversationHandler.DeleteConversation)

		// Daily task routes
		dailyTaskHandler := handlers.NewDailyTaskHandler()
		auth.POST("/daily-tasks", dailyTaskHandler.CreateDailyTask)
		auth.GET("/daily-tasks", dailyTaskHandler.GetDailyTasks)
		auth.GET("/daily-tasks/:id", dailyTaskHandler.GetDailyTaskDetail)
		auth.PUT("/daily-tasks/:id", dailyTaskHandler.UpdateDailyTask)
		auth.PATCH("/daily-tasks/:id/status", dailyTaskHandler.UpdateDailyTaskStatus)
		auth.DELETE("/daily-tasks/:id", dailyTaskHandler.DeleteDailyTask)
		auth.POST("/daily-tasks/:id/log", dailyTaskHandler.LogCompletion)
		auth.DELETE("/daily-tasks/:id/log/today", dailyTaskHandler.CancelTodayLog)
		auth.GET("/daily-tasks/:id/logs", dailyTaskHandler.GetLogs)
		auth.GET("/daily-tasks/:id/stats", dailyTaskHandler.GetStats)
	}

	return r
}
