package routes

import (
	"stocky/internal/handlers"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all application routes
func SetupRoutes(router *gin.Engine) {
	// Health check endpoint
	router.GET("/health", handlers.HealthCheck)
	
	// Initialize handlers
	rewardHandler := handlers.NewRewardHandler()
	
	// Reward endpoints
	router.POST("/reward", rewardHandler.CreateReward)
	router.POST("/reward/:rewardId/reverse", rewardHandler.ReverseReward)
	router.GET("/today-stocks/:userId", rewardHandler.GetTodayStocks)
	router.GET("/historical-inr/:userId", rewardHandler.GetHistoricalINR)
	router.GET("/stats/:userId", rewardHandler.GetStats)
	router.GET("/portfolio/:userId", rewardHandler.GetPortfolio)
	
	// API v1 routes group (for future endpoints)
	// v1 := router.Group("/api/v1")
	// {
	//     // Add your API routes here
	// }
}
