package services

import (
	"errors"
	"fmt"
	"stocky/internal/db"
	"stocky/internal/models"
	"time"

	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// RewardService handles reward-related business logic
type RewardService struct {
	priceService *PriceService
}

// NewRewardService creates a new reward service instance
func NewRewardService() *RewardService {
	return &RewardService{
		priceService: NewPriceService(),
	}
}

// CreateRewardRequest represents the request to create a reward
type CreateRewardRequest struct {
	UserID    string    `json:"userId" binding:"required"`
	Symbol    string    `json:"symbol" binding:"required"`
	Shares    float64   `json:"shares" binding:"required,gt=0"`
	Timestamp time.Time `json:"timestamp" binding:"required"`
}

// CreateRewardResponse represents the response after creating a reward
type CreateRewardResponse struct {
	Reward    *models.Reward        `json:"reward"`
	Ledger    []models.LedgerEntry  `json:"ledger"`
	TotalFees float64               `json:"totalFees"`
}

// Fee constants
const (
	BrokerageFee = 20.0
	STTFee       = 10.0
	GSTFee       = 5.0
	ExchangeFee  = 2.0
)

// CreateReward creates a new reward with associated ledger entries
func (rs *RewardService) CreateReward(req *CreateRewardRequest) (*CreateRewardResponse, error) {
	log.WithFields(log.Fields{
		"userId":    req.UserID,
		"symbol":    req.Symbol,
		"shares":    req.Shares,
		"timestamp": req.Timestamp,
	}).Info("Creating reward")

	// Validate request
	if err := rs.validateRequest(req); err != nil {
		log.WithError(err).Error("Reward validation failed")
		return nil, err
	}

	// Check for replay attack (duplicate userId + symbol + timestamp)
	if err := rs.checkReplayAttack(req); err != nil {
		log.WithError(err).Warn("Replay attack detected")
		return nil, err
	}

	// Get mock share price
	sharePrice := rs.priceService.GetRandomPrice(req.Symbol)
	stockCost := sharePrice * req.Shares
	totalFees := BrokerageFee + STTFee + GSTFee + ExchangeFee
	totalCashNeeded := stockCost + totalFees

	log.WithFields(log.Fields{
		"sharePrice":       sharePrice,
		"stockCost":        stockCost,
		"totalFees":        totalFees,
		"totalCashNeeded":  totalCashNeeded,
	}).Info("Calculated costs")

	// Start transaction
	var reward *models.Reward
	var ledgerEntries []models.LedgerEntry

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		// Create reward
		reward = &models.Reward{
			UserID:     req.UserID,
			Symbol:     req.Symbol,
			Shares:     req.Shares,
			RewardedAt: req.Timestamp,
		}

		if err := tx.Create(reward).Error; err != nil {
			log.WithError(err).Error("Failed to create reward")
			return fmt.Errorf("failed to create reward: %w", err)
		}

		log.WithField("rewardId", reward.ID).Info("Reward created successfully")

		// Generate ledger entries
		ledgerEntries = rs.generateLedgerEntries(reward, sharePrice, stockCost, totalCashNeeded)

		// Insert all ledger entries
		for i, entry := range ledgerEntries {
			if err := tx.Create(&entry).Error; err != nil {
				log.WithError(err).WithField("entryIndex", i).Error("Failed to create ledger entry")
				return fmt.Errorf("failed to create ledger entry: %w", err)
			}
			// Update the entry with the ID from database
			ledgerEntries[i] = entry
		}

		log.WithField("entriesCount", len(ledgerEntries)).Info("All ledger entries created successfully")

		return nil
	})

	if err != nil {
		log.WithError(err).Error("Transaction failed")
		return nil, err
	}

	log.Info("Reward and ledger entries created successfully")

	return &CreateRewardResponse{
		Reward:    reward,
		Ledger:    ledgerEntries,
		TotalFees: totalFees,
	}, nil
}

// validateRequest validates the create reward request
func (rs *RewardService) validateRequest(req *CreateRewardRequest) error {
	if req.UserID == "" {
		return errors.New("userId is required")
	}
	if req.Symbol == "" {
		return errors.New("symbol is required")
	}
	if req.Shares <= 0 {
		return errors.New("shares must be greater than 0")
	}
	if req.Timestamp.IsZero() {
		return errors.New("timestamp is required")
	}
	// Don't allow future timestamps
	if req.Timestamp.After(time.Now()) {
		return errors.New("timestamp cannot be in the future")
	}

	log.Debug("Request validation passed")
	return nil
}

// checkReplayAttack checks if the same request has been made before
func (rs *RewardService) checkReplayAttack(req *CreateRewardRequest) error {
	var count int64
	
	// Check if a reward with same userId, symbol, and timestamp already exists
	err := db.DB.Model(&models.Reward{}).
		Where("user_id = ? AND symbol = ? AND rewarded_at = ?", 
			req.UserID, req.Symbol, req.Timestamp).
		Count(&count).Error

	if err != nil {
		log.WithError(err).Error("Failed to check for replay attack")
		return fmt.Errorf("failed to check for duplicate: %w", err)
	}

	if count > 0 {
		return errors.New("duplicate reward detected: same userId, symbol, and timestamp already exists")
	}

	log.Debug("No replay attack detected")
	return nil
}

// generateLedgerEntries creates ledger entries for the reward
func (rs *RewardService) generateLedgerEntries(reward *models.Reward, sharePrice, stockCost, totalCashNeeded float64) []models.LedgerEntry {
	entries := []models.LedgerEntry{}

	// DEBIT: Stock Asset (in SHARES currency)
	entries = append(entries, models.LedgerEntry{
		RewardID:      &reward.ID,
		UserID:        reward.UserID,
		Symbol:        &reward.Symbol,
		EntryType:     models.EntryTypeDebit,
		Amount:        reward.Shares,
		Currency:      models.CurrencyShares,
		LedgerAccount: models.LedgerAccountStockAsset,
	})

	// CREDIT: Cash (total amount including stock cost and fees)
	entries = append(entries, models.LedgerEntry{
		RewardID:      &reward.ID,
		UserID:        reward.UserID,
		Symbol:        &reward.Symbol,
		EntryType:     models.EntryTypeCredit,
		Amount:        totalCashNeeded,
		Currency:      models.CurrencyINR,
		LedgerAccount: models.LedgerAccountCash,
	})

	// CREDIT: Brokerage Fee
	entries = append(entries, models.LedgerEntry{
		RewardID:      &reward.ID,
		UserID:        reward.UserID,
		Symbol:        nil,
		EntryType:     models.EntryTypeCredit,
		Amount:        BrokerageFee,
		Currency:      models.CurrencyINR,
		LedgerAccount: models.LedgerAccountBrokerageFee,
	})

	// CREDIT: STT Fee
	entries = append(entries, models.LedgerEntry{
		RewardID:      &reward.ID,
		UserID:        reward.UserID,
		Symbol:        nil,
		EntryType:     models.EntryTypeCredit,
		Amount:        STTFee,
		Currency:      models.CurrencyINR,
		LedgerAccount: models.LedgerAccountSTTFee,
	})

	// CREDIT: GST Fee
	entries = append(entries, models.LedgerEntry{
		RewardID:      &reward.ID,
		UserID:        reward.UserID,
		Symbol:        nil,
		EntryType:     models.EntryTypeCredit,
		Amount:        GSTFee,
		Currency:      models.CurrencyINR,
		LedgerAccount: models.LedgerAccountGSTFee,
	})

	// CREDIT: Exchange Fee
	entries = append(entries, models.LedgerEntry{
		RewardID:      &reward.ID,
		UserID:        reward.UserID,
		Symbol:        nil,
		EntryType:     models.EntryTypeCredit,
		Amount:        ExchangeFee,
		Currency:      models.CurrencyINR,
		LedgerAccount: models.LedgerAccountExchangeFee,
	})

	log.WithField("entriesCount", len(entries)).Debug("Generated ledger entries")
	return entries
}

// ReverseRewardResponse represents the response after reversing a reward
type ReverseRewardResponse struct {
	RewardID          uint                 `json:"rewardId"`
	ReversalLedger    []models.LedgerEntry `json:"reversalLedger"`
	ReversedAt        time.Time            `json:"reversedAt"`
}

// ReverseReward reverses a reward by creating opposite ledger entries
func (rs *RewardService) ReverseReward(rewardID uint) (*ReverseRewardResponse, error) {
	log.WithField("rewardId", rewardID).Info("Reversing reward")

	// Start a transaction
	tx := db.DB.Begin()
	if tx.Error != nil {
		log.WithError(tx.Error).Error("Failed to begin transaction")
		return nil, fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	// Rollback on any error
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.WithField("panic", r).Error("Panic occurred, transaction rolled back")
		}
	}()

	// 1. Fetch the reward with its ledger entries
	var reward models.Reward
	err := tx.Preload("LedgerEntries").First(&reward, rewardID).Error
	if err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.WithField("rewardId", rewardID).Warn("Reward not found")
			return nil, fmt.Errorf("reward with ID %d not found", rewardID)
		}
		log.WithError(err).Error("Failed to fetch reward")
		return nil, fmt.Errorf("failed to fetch reward: %w", err)
	}

	// 2. Check if already reversed
	if reward.Reversed {
		tx.Rollback()
		log.WithField("rewardId", rewardID).Warn("Reward already reversed")
		return nil, fmt.Errorf("reward with ID %d is already reversed", rewardID)
	}

	log.WithFields(log.Fields{
		"rewardId":          rewardID,
		"symbol":            reward.Symbol,
		"shares":            reward.Shares,
		"ledgerEntriesCount": len(reward.LedgerEntries),
	}).Info("Creating reversal ledger entries")

	// 3. Create opposite ledger entries (DEBIT ↔ CREDIT)
	reversalEntries := []models.LedgerEntry{}
	
	for _, entry := range reward.LedgerEntries {
		// Create opposite entry type
		oppositeEntryType := models.EntryTypeCredit
		if entry.EntryType == models.EntryTypeCredit {
			oppositeEntryType = models.EntryTypeDebit
		}

		reversalEntry := models.LedgerEntry{
			RewardID:      entry.RewardID,
			UserID:        entry.UserID,
			Symbol:        entry.Symbol,
			EntryType:     oppositeEntryType,
			Amount:        entry.Amount,
			Currency:      entry.Currency,
			LedgerAccount: entry.LedgerAccount,
		}

		// Save the reversal entry
		if err := tx.Create(&reversalEntry).Error; err != nil {
			tx.Rollback()
			log.WithError(err).Error("Failed to create reversal ledger entry")
			return nil, fmt.Errorf("failed to create reversal ledger entry: %w", err)
		}

		reversalEntries = append(reversalEntries, reversalEntry)

		log.WithFields(log.Fields{
			"originalEntryType": entry.EntryType,
			"reversalEntryType": oppositeEntryType,
			"amount":            entry.Amount,
			"currency":          entry.Currency,
			"ledgerAccount":     entry.LedgerAccount,
		}).Debug("Created reversal entry")
	}

	// 4. Mark the reward as reversed
	now := time.Now()
	reward.Reversed = true
	reward.ReversedAt = &now

	if err := tx.Save(&reward).Error; err != nil {
		tx.Rollback()
		log.WithError(err).Error("Failed to mark reward as reversed")
		return nil, fmt.Errorf("failed to mark reward as reversed: %w", err)
	}

	// 5. Commit transaction
	if err := tx.Commit().Error; err != nil {
		log.WithError(err).Error("Failed to commit reversal transaction")
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.WithFields(log.Fields{
		"rewardId":              rewardID,
		"reversalEntriesCount": len(reversalEntries),
		"reversedAt":            now,
	}).Info("Reward reversed successfully")

	return &ReverseRewardResponse{
		RewardID:       rewardID,
		ReversalLedger: reversalEntries,
		ReversedAt:     now,
	}, nil
}

// TodayReward represents a reward event from today
type TodayReward struct {
	ID         uint      `json:"id"`
	Symbol     string    `json:"symbol"`
	Shares     float64   `json:"shares"`
	RewardedAt time.Time `json:"rewardedAt"`
}

// GetTodayRewards returns all rewards for a user that were created today
func (rs *RewardService) GetTodayRewards(userID string) ([]TodayReward, error) {
	log.WithField("userId", userID).Info("Fetching today's rewards")

	// Get today's date range (start and end of day)
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	var rewards []models.Reward
	err := db.DB.Where("user_id = ? AND rewarded_at >= ? AND rewarded_at < ?", 
		userID, startOfDay, endOfDay).
		Order("rewarded_at DESC").
		Find(&rewards).Error

	if err != nil {
		log.WithError(err).Error("Failed to fetch today's rewards")
		return nil, fmt.Errorf("failed to fetch rewards: %w", err)
	}

	log.WithField("count", len(rewards)).Info("Fetched today's rewards")

	// Convert to response format with rounded shares
	result := make([]TodayReward, len(rewards))
	for i, r := range rewards {
		result[i] = TodayReward{
			ID:         r.ID,
			Symbol:     r.Symbol,
			Shares:     roundTo(r.Shares, 6),
			RewardedAt: r.RewardedAt,
		}
	}

	return result, nil
}

// HistoricalINRValue represents INR value for a specific date
type HistoricalINRValue struct {
	Date     string  `json:"date"`
	INRValue float64 `json:"inrValue"`
}

// GetHistoricalINR returns historical INR values grouped by date
func (rs *RewardService) GetHistoricalINR(userID string) ([]HistoricalINRValue, error) {
	log.WithField("userId", userID).Info("Fetching historical INR values")

	// Get all rewards for the user, grouped by date
	var rewards []models.Reward
	err := db.DB.Where("user_id = ?", userID).
		Order("rewarded_at ASC").
		Find(&rewards).Error

	if err != nil {
		log.WithError(err).Error("Failed to fetch rewards for historical INR")
		return nil, fmt.Errorf("failed to fetch rewards: %w", err)
	}

	log.WithField("totalRewards", len(rewards)).Info("Processing rewards for historical INR")

	// Get all stock adjustments (for splits, reverse splits, etc.)
	var adjustments []models.StockAdjustment
	err = db.DB.Order("effective_date ASC").Find(&adjustments).Error
	if err != nil {
		log.WithError(err).Warn("Failed to fetch stock adjustments, continuing without them")
	}

	// Group by date and sum shares by symbol
	dateSymbolShares := make(map[string]map[string]float64)
	
	for _, reward := range rewards {
		dateStr := reward.RewardedAt.Format("2006-01-02")
		
		if dateSymbolShares[dateStr] == nil {
			dateSymbolShares[dateStr] = make(map[string]float64)
		}
		
		dateSymbolShares[dateStr][reward.Symbol] += reward.Shares
	}

	// Calculate INR value for each date
	var result []HistoricalINRValue
	
	for dateStr, symbolShares := range dateSymbolShares {
		totalINR := 0.0
		
		// Parse date for comparison with adjustment dates
		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			log.WithError(err).Warnf("Failed to parse date %s", dateStr)
			date = time.Now()
		}
		
		for symbol, shares := range symbolShares {
			// Apply stock adjustments (splits) for this symbol
			adjustedShares := rs.applyStockAdjustments(symbol, shares, date, adjustments)
			
			if adjustedShares != shares {
				log.WithFields(log.Fields{
					"symbol":         symbol,
					"originalShares": shares,
					"adjustedShares": adjustedShares,
					"date":           dateStr,
				}).Info("Applied stock adjustments")
			}
			
			price := rs.priceService.GetRandomPrice(symbol)
			inrValue := adjustedShares * price
			totalINR += inrValue
			
			log.WithFields(log.Fields{
				"date":     dateStr,
				"symbol":   symbol,
				"shares":   adjustedShares,
				"price":    price,
				"inrValue": inrValue,
			}).Debug("Calculated INR for symbol on date")
		}
		
		result = append(result, HistoricalINRValue{
			Date:     dateStr,
			INRValue: roundTo(totalINR, 4),
		})
	}

	// Sort by date
	for i := 0; i < len(result)-1; i++ {
		for j := i + 1; j < len(result); j++ {
			if result[i].Date > result[j].Date {
				result[i], result[j] = result[j], result[i]
			}
		}
	}

	log.WithField("dateCount", len(result)).Info("Completed historical INR calculation")
	return result, nil
}

// StatsResponse represents user statistics
type StatsResponse struct {
	Today                 map[string]float64 `json:"today"`
	CurrentPortfolioValue float64            `json:"currentPortfolioValue"`
}

// GetStats returns statistics for a user
func (rs *RewardService) GetStats(userID string) (*StatsResponse, error) {
	log.WithField("userId", userID).Info("Fetching user stats")

	// Get today's rewards
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	var todayRewards []models.Reward
	err := db.DB.Where("user_id = ? AND rewarded_at >= ? AND rewarded_at < ?",
		userID, startOfDay, endOfDay).
		Find(&todayRewards).Error

	if err != nil {
		log.WithError(err).Error("Failed to fetch today's rewards for stats")
		return nil, fmt.Errorf("failed to fetch today's rewards: %w", err)
	}

	// Group today's rewards by symbol
	todayBySymbol := make(map[string]float64)
	for _, reward := range todayRewards {
		todayBySymbol[reward.Symbol] += reward.Shares
	}

	// Round today's shares to 6 decimals
	for symbol := range todayBySymbol {
		todayBySymbol[symbol] = roundTo(todayBySymbol[symbol], 6)
	}

	log.WithField("todaySymbols", len(todayBySymbol)).Info("Calculated today's stats")

	// Get all rewards for portfolio value
	var allRewards []models.Reward
	err = db.DB.Where("user_id = ?", userID).Find(&allRewards).Error

	if err != nil {
		log.WithError(err).Error("Failed to fetch all rewards for portfolio value")
		return nil, fmt.Errorf("failed to fetch rewards: %w", err)
	}

	// Calculate total shares by symbol
	portfolioShares := make(map[string]float64)
	for _, reward := range allRewards {
		portfolioShares[reward.Symbol] += reward.Shares
	}

	// Calculate current portfolio value
	totalValue := 0.0
	for symbol, shares := range portfolioShares {
		price := rs.priceService.GetRandomPrice(symbol)
		value := shares * price
		totalValue += value
		
		log.WithFields(log.Fields{
			"symbol": symbol,
			"shares": shares,
			"price":  price,
			"value":  value,
		}).Debug("Calculated portfolio value for symbol")
	}

	response := &StatsResponse{
		Today:                 todayBySymbol,
		CurrentPortfolioValue: roundTo(totalValue, 4),
	}

	log.WithFields(log.Fields{
		"todaySymbols":    len(todayBySymbol),
		"portfolioValue":  response.CurrentPortfolioValue,
	}).Info("Stats calculation completed")

	return response, nil
}

// PortfolioItem represents a portfolio holding
type PortfolioItem struct {
	Symbol       string  `json:"symbol"`
	Shares       float64 `json:"shares"`
	CurrentPrice float64 `json:"currentPrice"`
	INRValue     float64 `json:"inrValue"`
}

// GetPortfolio returns the user's complete portfolio
func (rs *RewardService) GetPortfolio(userID string) ([]PortfolioItem, error) {
	log.WithField("userId", userID).Info("Fetching user portfolio")

	// Get all rewards for the user
	var rewards []models.Reward
	err := db.DB.Where("user_id = ?", userID).Find(&rewards).Error

	if err != nil {
		log.WithError(err).Error("Failed to fetch rewards for portfolio")
		return nil, fmt.Errorf("failed to fetch rewards: %w", err)
	}

	log.WithField("totalRewards", len(rewards)).Info("Processing portfolio")

	// Get all stock adjustments
	var adjustments []models.StockAdjustment
	err = db.DB.Order("effective_date ASC").Find(&adjustments).Error
	if err != nil {
		log.WithError(err).Warn("Failed to fetch stock adjustments, continuing without them")
	}

	// Group by symbol and apply adjustments
	symbolShares := make(map[string]float64)
	for _, reward := range rewards {
		// Apply stock adjustments for each reward based on its reward date
		adjustedShares := rs.applyStockAdjustments(reward.Symbol, reward.Shares, reward.RewardedAt, adjustments)
		symbolShares[reward.Symbol] += adjustedShares
	}

	// Calculate portfolio items with current prices
	var portfolio []PortfolioItem
	
	for symbol, shares := range symbolShares {
		price := rs.priceService.GetRandomPrice(symbol)
		inrValue := shares * price
		
		portfolio = append(portfolio, PortfolioItem{
			Symbol:       symbol,
			Shares:       roundTo(shares, 6),
			CurrentPrice: roundTo(price, 4),
			INRValue:     roundTo(inrValue, 4),
		})
		
		log.WithFields(log.Fields{
			"symbol":   symbol,
			"shares":   shares,
			"price":    price,
			"inrValue": inrValue,
		}).Debug("Processed portfolio item")
	}

	// Sort by symbol for consistent output
	for i := 0; i < len(portfolio)-1; i++ {
		for j := i + 1; j < len(portfolio); j++ {
			if portfolio[i].Symbol > portfolio[j].Symbol {
				portfolio[i], portfolio[j] = portfolio[j], portfolio[i]
			}
		}
	}

	log.WithField("portfolioItems", len(portfolio)).Info("Portfolio calculation completed")
	return portfolio, nil
}

// roundTo rounds a float64 to a specified number of decimal places
func roundTo(value float64, decimals int) float64 {
	multiplier := 1.0
	for i := 0; i < decimals; i++ {
		multiplier *= 10
	}
	return float64(int(value*multiplier+0.5)) / multiplier
}

// applyStockAdjustments applies stock split factors to shares
func (rs *RewardService) applyStockAdjustments(symbol string, shares float64, rewardDate time.Time, adjustments []models.StockAdjustment) float64 {
	adjustedShares := shares
	
	// Apply all adjustments that occurred after the reward date
	for _, adj := range adjustments {
		// Only apply adjustments for this symbol that occurred after the reward date
		if adj.Symbol == symbol && adj.EffectiveDate.After(rewardDate) {
			adjustedShares *= adj.Factor
			
			log.WithFields(log.Fields{
				"symbol":         symbol,
				"adjustmentType": adj.AdjustmentType,
				"factor":         adj.Factor,
				"effectiveDate":  adj.EffectiveDate.Format("2006-01-02"),
				"rewardDate":     rewardDate.Format("2006-01-02"),
				"beforeShares":   shares,
				"afterShares":    adjustedShares,
			}).Debug("Applied stock adjustment")
		}
	}
	
	return roundTo(adjustedShares, 6)
}
