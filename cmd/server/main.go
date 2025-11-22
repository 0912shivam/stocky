package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"stocky/internal/config"
	"stocky/internal/db"
	"stocky/internal/routes"
	"stocky/internal/services"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func main() {
	// Initialize Logrus
	initLogger()

	// Print startup instructions
	printStartupInstructions()

	log.Info("Starting Stocky application...")

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Ensure database exists (create if not)
	log.Info("Ensuring database exists...")
	if err := db.EnsureDatabaseExists(
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
	); err != nil {
		log.Fatalf("Failed to ensure database exists: %v", err)
	}

	// Initialize database connection
	if err := db.InitDB(cfg.GetDSN()); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.CloseDB()

	// Run database migrations
	if err := db.Migrate(); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	// Create enum type constraints
	if err := db.CreateEnumTypes(); err != nil {
		log.Warnf("Failed to create enum constraints: %v", err)
	}

	// Database ready
	log.Info("✅ Database ready.")

	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	// Create Gin router
	router := gin.New()

	// Middlewares
	router.Use(gin.Recovery())
	router.Use(LoggingMiddleware())

	// Setup routes
	routes.SetupRoutes(router)

	// Initialize and start cron service
	cronService := services.NewCronService()
	if err := cronService.Start(); err != nil {
		log.Fatalf("Failed to start cron service: %v", err)
	}
	defer cronService.Stop()

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Infof("Server starting on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Info("Server exited successfully")
}

// initLogger configures Logrus
func initLogger() {
	log.SetFormatter(&log.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})
	log.SetOutput(os.Stdout)
	log.SetLevel(log.InfoLevel)
}

// LoggingMiddleware logs HTTP requests using Logrus
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// Process request
		c.Next()

		// Log request details
		duration := time.Since(startTime)
		log.WithFields(log.Fields{
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"status":     c.Writer.Status(),
			"duration":   duration,
			"client_ip":  c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
		}).Info("HTTP Request")
	}
}

// printStartupInstructions prints formatted startup instructions
func printStartupInstructions() {
	fmt.Println()
	fmt.Println("╔════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    Stocky - Setup Guide                       ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("📋 Quick Start:")
	fmt.Println()
	fmt.Println("   1️⃣  Ensure PostgreSQL is running:")
	fmt.Println("       Windows: .\\make.ps1 start-pg")
	fmt.Println("       Or manually: net start postgresql-x64-16")
	fmt.Println()
	fmt.Println("   2️⃣  Start the server:")
	fmt.Println("       .\\make.ps1 run")
	fmt.Println()
	fmt.Println("   3️⃣  Verify health:")
	fmt.Println("       Visit: http://localhost:8080/health")
	fmt.Println("       Or: curl http://localhost:8080/health")
	fmt.Println()
	fmt.Println("🛠️  Other Commands:")
	fmt.Println("   .\\make.ps1 build      - Build binary")
	fmt.Println("   .\\make.ps1 test       - Run tests")
	fmt.Println("   .\\make.ps1 createdb   - Create database manually")
	fmt.Println("   .\\make.ps1 dropdb     - Drop database (testing)")
	fmt.Println()
	fmt.Println("📚 Full Documentation: README.md")
	fmt.Println()
	fmt.Println("════════════════════════════════════════════════════════════════")
	fmt.Println()
}
