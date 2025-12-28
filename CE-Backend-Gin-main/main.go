package main

import (
	"log"
	"net/http"
	"time"

	"saas-backend-gin/config"
	"saas-backend-gin/crons"
	"saas-backend-gin/database"
	_ "saas-backend-gin/docs"
	"saas-backend-gin/routes"

	"github.com/joho/godotenv"
)

// @title SAAS Backend API
// @version 1.0
// @description This is a SAAS backend server using Gin.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description JWT token (without Bearer prefix)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	cfg := config.LoadConfig()

	db, err := database.InitDB(cfg)
	if err != nil {
		panic(err)
	}
	defer database.CloseDB(db)

	// 启动定时任务
	crons.InitCronJobs()
	defer crons.StopCronJobs()

	r := routes.SetupRoutes()

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("Server starting on port %s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}
