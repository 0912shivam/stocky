package services

import (
	"math/rand"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
)

// PriceCache stores last-known prices in memory
type PriceCache struct {
	prices    map[string]float64
	mutex     sync.RWMutex
	lastFetch map[string]time.Time
}

// Global price cache instance
var priceCache = &PriceCache{
	prices:    make(map[string]float64),
	lastFetch: make(map[string]time.Time),
}

// PriceService handles stock price operations
type PriceService struct {
	cache *PriceCache
}

// NewPriceService creates a new price service instance
func NewPriceService() *PriceService {
	return &PriceService{
		cache: priceCache,
	}
}

// GetRandomPrice returns a mock random price for a given symbol
// Stores last-known price in memory and falls back to it on failure
func (ps *PriceService) GetRandomPrice(symbol string) float64 {
	ps.cache.mutex.Lock()
	defer ps.cache.mutex.Unlock()

	// Try to fetch new price (simulated)
	price, err := ps.fetchPriceFromMarket(symbol)
	
	if err != nil {
		// Fall back to last-known price
		if lastPrice, exists := ps.cache.prices[symbol]; exists {
			log.WithFields(log.Fields{
				"symbol":    symbol,
				"lastPrice": lastPrice,
				"error":     err.Error(),
			}).Warn("Failed to fetch new price, using last-known price")
			return lastPrice
		}
		
		// If no cached price, generate a default
		log.WithFields(log.Fields{
			"symbol": symbol,
			"error":  err.Error(),
		}).Warn("No cached price available, generating default")
		price = 1000.0 // Default fallback price
	}

	// Store in cache
	ps.cache.prices[symbol] = price
	ps.cache.lastFetch[symbol] = time.Now()

	log.WithFields(log.Fields{
		"symbol":    symbol,
		"price":     price,
		"cached":    true,
		"fetchTime": time.Now().Format(time.RFC3339),
	}).Info("Price fetched and cached")

	return price
}

// fetchPriceFromMarket simulates fetching price from market API
// In production, this would call an actual market data API
func (ps *PriceService) fetchPriceFromMarket(symbol string) (float64, error) {
	// Simulate 95% success rate
	if rand.Float64() < 0.05 {
		return 0, &PriceServiceError{Symbol: symbol, Message: "market API unavailable"}
	}

	// Generate random price between 100 and 5000 INR
	price := 100.0 + rand.Float64()*4900.0

	// Round to 2 decimal places
	price = float64(int(price*100)) / 100

	return price, nil
}

// GetCachedPrice returns the last-known price for a symbol
func (ps *PriceService) GetCachedPrice(symbol string) (float64, bool) {
	ps.cache.mutex.RLock()
	defer ps.cache.mutex.RUnlock()

	price, exists := ps.cache.prices[symbol]
	if exists {
		log.WithFields(log.Fields{
			"symbol": symbol,
			"price":  price,
		}).Debug("Retrieved cached price")
	}
	return price, exists
}

// RefreshAllPrices refreshes prices for all symbols in cache
func (ps *PriceService) RefreshAllPrices() int {
	ps.cache.mutex.Lock()
	symbols := make([]string, 0, len(ps.cache.prices))
	for symbol := range ps.cache.prices {
		symbols = append(symbols, symbol)
	}
	ps.cache.mutex.Unlock()

	refreshed := 0
	for _, symbol := range symbols {
		_ = ps.GetRandomPrice(symbol) // This will update cache
		refreshed++
	}

	log.WithField("count", refreshed).Info("Refreshed all cached prices")
	return refreshed
}

// GetSharePrice is an alias for GetRandomPrice (for clarity in usage)
func GetRandomPrice(symbol string) float64 {
	ps := NewPriceService()
	return ps.GetRandomPrice(symbol)
}

// PriceServiceError represents a price service error
type PriceServiceError struct {
	Symbol  string
	Message string
}

func (e *PriceServiceError) Error() string {
	return e.Message
}

// CalculateTotalCost calculates the total cost including fees
func CalculateTotalCost(sharePrice float64, shares float64, fees float64) float64 {
	stockCost := sharePrice * shares
	totalCost := stockCost + fees
	
	log.WithFields(log.Fields{
		"sharePrice": sharePrice,
		"shares":     shares,
		"stockCost":  stockCost,
		"fees":       fees,
		"totalCost":  totalCost,
	}).Debug("Calculated total cost")
	
	return totalCost
}
