package services

import (
	"time"

	"github.com/robfig/cron/v3"
	log "github.com/sirupsen/logrus"
)

// CronService manages scheduled tasks
type CronService struct {
	cron         *cron.Cron
	priceService *PriceService
}

// NewCronService creates a new cron service instance
func NewCronService() *CronService {
	return &CronService{
		cron:         cron.New(),
		priceService: NewPriceService(),
	}
}

// Start begins all scheduled tasks
func (cs *CronService) Start() error {
	log.Info("Starting cron service...")

	// Schedule hourly price refresh (every hour at minute 0)
	_, err := cs.cron.AddFunc("0 * * * *", cs.refreshPrices)
	if err != nil {
		log.WithError(err).Error("Failed to schedule price refresh job")
		return err
	}

	log.Info("Scheduled hourly price refresh job")

	// Start the cron scheduler
	cs.cron.Start()
	
	log.Info("Cron service started successfully")
	return nil
}

// Stop gracefully stops all scheduled tasks
func (cs *CronService) Stop() {
	log.Info("Stopping cron service...")
	cs.cron.Stop()
	log.Info("Cron service stopped")
}

// refreshPrices is the hourly job that refreshes all cached prices
func (cs *CronService) refreshPrices() {
	startTime := time.Now()
	
	log.WithField("time", startTime.Format(time.RFC3339)).Info("Starting hourly price refresh")

	// Refresh all prices
	count := cs.priceService.RefreshAllPrices()

	duration := time.Since(startTime)

	log.WithFields(log.Fields{
		"symbolsRefreshed": count,
		"duration":         duration.String(),
		"completedAt":      time.Now().Format(time.RFC3339),
	}).Info("Hourly price refresh completed")
}

// ForceRefresh manually triggers a price refresh (for testing/admin use)
func (cs *CronService) ForceRefresh() int {
	log.Info("Manual price refresh triggered")
	count := cs.priceService.RefreshAllPrices()
	log.WithField("symbolsRefreshed", count).Info("Manual price refresh completed")
	return count
}
