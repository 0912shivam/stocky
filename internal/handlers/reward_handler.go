package handlers

import (
	"fmt"
	"net/http"
	"stocky/internal/services"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

// RewardHandler handles reward-related HTTP requests
type RewardHandler struct {
	rewardService *services.RewardService
}

// NewRewardHandler creates a new reward handler instance
func NewRewardHandler() *RewardHandler {
	return &RewardHandler{
		rewardService: services.NewRewardService(),
	}
}

// CreateReward handles POST /reward requests
// @Summary Create a new reward
// @Description Create a new reward with associated ledger entries for share purchase
// @Tags rewards
// @Accept json
// @Produce json
// @Param request body services.CreateRewardRequest true "Create Reward Request"
// @Success 201 {object} services.CreateRewardResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse "Duplicate/Replay attack"
// @Failure 500 {object} ErrorResponse
// @Router /reward [post]
func (h *RewardHandler) CreateReward(c *gin.Context) {
	log.Info("POST /reward - Create reward request received")

	var req services.CreateRewardRequest
	
	// Bind and validate request
	if err := c.ShouldBindJSON(&req); err != nil {
		log.WithError(err).Error("Invalid request body")
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
		})
		return
	}

	log.WithFields(log.Fields{
		"userId":    req.UserID,
		"symbol":    req.Symbol,
		"shares":    req.Shares,
		"timestamp": req.Timestamp,
	}).Info("Processing create reward request")

	// Create reward
	response, err := h.rewardService.CreateReward(&req)
	if err != nil {
		// Check if it's a duplicate/replay attack
		if err.Error() == "duplicate reward detected: same userId, symbol, and timestamp already exists" {
			log.WithError(err).Warn("Duplicate reward request")
			c.JSON(http.StatusConflict, ErrorResponse{
				Error:   "Duplicate Request",
				Message: err.Error(),
			})
			return
		}

		// Check if it's a validation error
		if err.Error() == "userId is required" || 
		   err.Error() == "symbol is required" || 
		   err.Error() == "shares must be greater than 0" ||
		   err.Error() == "timestamp is required" ||
		   err.Error() == "timestamp cannot be in the future" {
			log.WithError(err).Error("Validation failed")
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "Validation Error",
				Message: err.Error(),
			})
			return
		}

		// Generic error
		log.WithError(err).Error("Failed to create reward")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal Server Error",
			Message: "Failed to create reward",
		})
		return
	}

	log.WithFields(log.Fields{
		"rewardId":   response.Reward.ID,
		"totalFees":  response.TotalFees,
		"entries":    len(response.Ledger),
	}).Info("Reward created successfully")

	c.JSON(http.StatusCreated, response)
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// GetTodayStocks handles GET /today-stocks/:userId requests
// @Summary Get today's rewards
// @Description Get all rewards for a user that were created today
// @Tags rewards
// @Produce json
// @Param userId path string true "User ID"
// @Success 200 {array} services.TodayReward
// @Failure 500 {object} ErrorResponse
// @Router /today-stocks/{userId} [get]
func (h *RewardHandler) GetTodayStocks(c *gin.Context) {
	userID := c.Param("userId")
	
	log.WithField("userId", userID).Info("GET /today-stocks/:userId - Request received")

	rewards, err := h.rewardService.GetTodayRewards(userID)
	if err != nil {
		log.WithError(err).Error("Failed to fetch today's rewards")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal Server Error",
			Message: "Failed to fetch today's rewards",
		})
		return
	}

	log.WithFields(log.Fields{
		"userId": userID,
		"count":  len(rewards),
	}).Info("Today's rewards fetched successfully")

	c.JSON(http.StatusOK, rewards)
}

// GetHistoricalINR handles GET /historical-inr/:userId requests
// @Summary Get historical INR values
// @Description Get historical INR values grouped by date for a user
// @Tags rewards
// @Produce json
// @Param userId path string true "User ID"
// @Success 200 {array} services.HistoricalINRValue
// @Failure 500 {object} ErrorResponse
// @Router /historical-inr/{userId} [get]
func (h *RewardHandler) GetHistoricalINR(c *gin.Context) {
	userID := c.Param("userId")
	
	log.WithField("userId", userID).Info("GET /historical-inr/:userId - Request received")

	historical, err := h.rewardService.GetHistoricalINR(userID)
	if err != nil {
		log.WithError(err).Error("Failed to fetch historical INR")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal Server Error",
			Message: "Failed to fetch historical INR values",
		})
		return
	}

	log.WithFields(log.Fields{
		"userId":    userID,
		"dateCount": len(historical),
	}).Info("Historical INR fetched successfully")

	c.JSON(http.StatusOK, historical)
}

// GetStats handles GET /stats/:userId requests
// @Summary Get user statistics
// @Description Get today's rewards and current portfolio value for a user
// @Tags rewards
// @Produce json
// @Param userId path string true "User ID"
// @Success 200 {object} services.StatsResponse
// @Failure 500 {object} ErrorResponse
// @Router /stats/{userId} [get]
func (h *RewardHandler) GetStats(c *gin.Context) {
	userID := c.Param("userId")
	
	log.WithField("userId", userID).Info("GET /stats/:userId - Request received")

	stats, err := h.rewardService.GetStats(userID)
	if err != nil {
		log.WithError(err).Error("Failed to fetch user stats")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal Server Error",
			Message: "Failed to fetch user statistics",
		})
		return
	}

	log.WithFields(log.Fields{
		"userId":         userID,
		"todaySymbols":   len(stats.Today),
		"portfolioValue": stats.CurrentPortfolioValue,
	}).Info("User stats fetched successfully")

	c.JSON(http.StatusOK, stats)
}

// GetPortfolio handles GET /portfolio/:userId requests
// @Summary Get user portfolio
// @Description Get complete portfolio with current prices and values for a user
// @Tags rewards
// @Produce json
// @Param userId path string true "User ID"
// @Success 200 {array} services.PortfolioItem
// @Failure 500 {object} ErrorResponse
// @Router /portfolio/{userId} [get]
func (h *RewardHandler) GetPortfolio(c *gin.Context) {
	userID := c.Param("userId")
	
	log.WithField("userId", userID).Info("GET /portfolio/:userId - Request received")

	portfolio, err := h.rewardService.GetPortfolio(userID)
	if err != nil {
		log.WithError(err).Error("Failed to fetch user portfolio")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal Server Error",
			Message: "Failed to fetch user portfolio",
		})
		return
	}

	log.WithFields(log.Fields{
		"userId":         userID,
		"portfolioItems": len(portfolio),
	}).Info("User portfolio fetched successfully")

	c.JSON(http.StatusOK, portfolio)
}

// ReverseReward handles POST /reward/:rewardId/reverse requests
// @Summary Reverse a reward
// @Description Reverses a reward by creating opposite ledger entries (DEBIT↔CREDIT). Never deletes entries.
// @Tags rewards
// @Produce json
// @Param rewardId path int true "Reward ID"
// @Success 200 {object} services.ReverseRewardResponse
// @Failure 400 {object} ErrorResponse "Invalid reward ID"
// @Failure 404 {object} ErrorResponse "Reward not found"
// @Failure 409 {object} ErrorResponse "Reward already reversed"
// @Failure 500 {object} ErrorResponse
// @Router /reward/{rewardId}/reverse [post]
func (h *RewardHandler) ReverseReward(c *gin.Context) {
	rewardIDStr := c.Param("rewardId")
	
	log.WithField("rewardId", rewardIDStr).Info("POST /reward/:rewardId/reverse - Reverse reward request received")

	// Parse reward ID
	var rewardID uint
	if _, err := fmt.Sscanf(rewardIDStr, "%d", &rewardID); err != nil {
		log.WithError(err).Error("Invalid reward ID format")
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Request",
			Message: "Reward ID must be a valid positive integer",
		})
		return
	}

	// Call service to reverse the reward
	response, err := h.rewardService.ReverseReward(rewardID)
	if err != nil {
		// Check error type for appropriate status code
		if err.Error() == fmt.Sprintf("reward with ID %d not found", rewardID) {
			log.WithField("rewardId", rewardID).Warn("Reward not found")
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "Not Found",
				Message: err.Error(),
			})
			return
		}

		if err.Error() == fmt.Sprintf("reward with ID %d is already reversed", rewardID) {
			log.WithField("rewardId", rewardID).Warn("Reward already reversed")
			c.JSON(http.StatusConflict, ErrorResponse{
				Error:   "Conflict",
				Message: err.Error(),
			})
			return
		}

		log.WithError(err).Error("Failed to reverse reward")
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal Server Error",
			Message: "Failed to reverse reward",
		})
		return
	}

	log.WithFields(log.Fields{
		"rewardId":              rewardID,
		"reversalEntriesCount": len(response.ReversalLedger),
	}).Info("Reward reversed successfully")

	c.JSON(http.StatusOK, response)
}
