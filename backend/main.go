package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"time"
)

func main() {
	initDB()

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	api := r.Group("/api")
	api.POST("/shifts", CreateShift)
	api.GET("/shifts", GetShiftInstancesAPI)
	api.PUT("/shifts/:id", UpdateSeries)
	api.DELETE("/shifts/:id", DeleteSeries)

	api.PUT("/shifts/:id/occurrence", EditOccurrence)
	api.DELETE("/shifts/:id/occurrence", DeleteOccurrence)
	api.POST("/shifts/:id/skip", SkipFuture)
	r.Run(":9999")
}
