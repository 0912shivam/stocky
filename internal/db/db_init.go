package db

import (
	"fmt"

	log "github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DatabaseExists checks if a database exists in PostgreSQL
func DatabaseExists(host, port, user, password, dbName string) (bool, error) {
	// Connect to 'postgres' default database to check if target database exists
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=disable",
		host, port, user, password)

	log.WithFields(log.Fields{
		"host":   host,
		"port":   port,
		"dbname": "postgres",
	}).Debug("Connecting to PostgreSQL to check database existence")

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: nil, // Disable GORM logging for this check
	})
	if err != nil {
		log.WithError(err).Error("Failed to connect to PostgreSQL")
		return false, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return false, err
	}
	defer sqlDB.Close()

	// Query to check if database exists
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)"
	err = db.Raw(query, dbName).Scan(&exists).Error
	if err != nil {
		log.WithError(err).Error("Failed to check database existence")
		return false, fmt.Errorf("failed to check database existence: %w", err)
	}

	log.WithFields(log.Fields{
		"database": dbName,
		"exists":   exists,
	}).Debug("Database existence check completed")

	return exists, nil
}

// CreateDatabase creates a new database in PostgreSQL
func CreateDatabase(host, port, user, password, dbName string) error {
	// Connect to 'postgres' default database to create new database
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=disable",
		host, port, user, password)

	log.WithFields(log.Fields{
		"host":   host,
		"port":   port,
		"target": dbName,
	}).Info("Connecting to PostgreSQL to create database")

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: nil, // Disable GORM logging for this operation
	})
	if err != nil {
		log.WithError(err).Error("Failed to connect to PostgreSQL")
		return fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	// Create database using raw SQL
	createSQL := fmt.Sprintf("CREATE DATABASE %s", dbName)
	log.WithField("sql", createSQL).Debug("Executing SQL")

	err = db.Exec(createSQL).Error
	if err != nil {
		log.WithError(err).Error("Failed to create database")
		return fmt.Errorf("failed to create database: %w", err)
	}

	log.WithField("database", dbName).Info("Database created successfully")
	return nil
}

// DropDatabase drops a database in PostgreSQL
func DropDatabase(host, port, user, password, dbName string) error {
	// Connect to 'postgres' default database to drop target database
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=disable",
		host, port, user, password)

	log.WithFields(log.Fields{
		"host":   host,
		"port":   port,
		"target": dbName,
	}).Warn("Connecting to PostgreSQL to drop database")

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: nil,
	})
	if err != nil {
		log.WithError(err).Error("Failed to connect to PostgreSQL")
		return fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	// Terminate active connections to the database
	terminateSQL := fmt.Sprintf(`
		SELECT pg_terminate_backend(pg_stat_activity.pid)
		FROM pg_stat_activity
		WHERE pg_stat_activity.datname = '%s'
		AND pid <> pg_backend_pid()
	`, dbName)
	
	log.Debug("Terminating active connections")
	db.Exec(terminateSQL)

	// Drop database using raw SQL
	dropSQL := fmt.Sprintf("DROP DATABASE IF EXISTS %s", dbName)
	log.WithField("sql", dropSQL).Debug("Executing SQL")

	err = db.Exec(dropSQL).Error
	if err != nil {
		log.WithError(err).Error("Failed to drop database")
		return fmt.Errorf("failed to drop database: %w", err)
	}

	log.WithField("database", dbName).Warn("Database dropped successfully")
	return nil
}

// EnsureDatabaseExists checks if database exists and creates it if it doesn't
func EnsureDatabaseExists(host, port, user, password, dbName string) error {
	log.WithField("database", dbName).Info("Checking if database exists...")

	exists, err := DatabaseExists(host, port, user, password, dbName)
	if err != nil {
		return err
	}

	if exists {
		log.WithField("database", dbName).Info("Database already exists")
		return nil
	}

	log.WithField("database", dbName).Warn("Database does not exist, creating...")
	err = CreateDatabase(host, port, user, password, dbName)
	if err != nil {
		return err
	}

	log.WithField("database", dbName).Info("Database created successfully")
	return nil
}
