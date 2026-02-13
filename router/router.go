package router

import (
	"job-context-service/controller"
	"job-context-service/helper"
	"job-context-service/middleware"
	"job-context-service/pkg/logger"
	"log"

	"github.com/gin-gonic/gin"
)

func StartGin() {
	// 1. Init logger
	if err := logger.Init(); err != nil {
		log.Fatal(err)
	}
	defer logger.Sync()

	// 2. Init DB
	helper.InitDB()

	// 3. Create Gin router
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.Logger())

	// 4. Register Job routes
	jobGroup := r.Group("/api/v1/jobs")
	{
		jobGroup.POST("", controller.CreateJob)
		jobGroup.GET("/:job_id", controller.GetJob)
		jobGroup.PATCH("/:job_id/status", controller.UpdateJobStatus)
		jobGroup.GET("", controller.ListJobs)
	}

	// 5. Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 6. Run server
	logger.Log.Info("Server running on :8080")
	r.Run(":8080")
}
