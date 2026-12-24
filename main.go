package main

import (
	"app-netverse/bootstrap"
	"app-netverse/database"
	"app-netverse/jobs"
	"app-netverse/middlewares"
	"app-netverse/routers"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	app, err := bootstrap.Initialize()
	if err != nil {
		log.Fatal(err)
	}

	database.AutoMigrate(app.DB)

	jobs.AttendanceScheduler.Start()
	jobs.Backfill.Run()

	r := gin.Default()
	r.Use(
		middlewares.CORS(),
		middlewares.RequestID(),
		middlewares.RequestSizeLimit(6<<20),
		middlewares.RateLimit(120, time.Minute),
	)

	// Setup Routes
	routers.SetupRouters(r)
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Backend Golang is Running",
		})
	})

	port := app.Config.Port
	log.Println("Server is running on port " + port + "...")
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
