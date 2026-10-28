package database

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type LoggerConfig struct {
	SlowThreshold             time.Duration
	LogLevel                  logger.LogLevel
	IgnoreRecordNotFoundError bool
	Colorful                  bool
}

func NewLoggerConfig() (*LoggerConfig, error) {
	slowThreshold, err := time.ParseDuration(os.Getenv("SLOW_THRESHOLD"))
	if err != nil {
		return nil, err
	}

	logLevel := logger.Info
	if os.Getenv("LOG_LEVEL") == "error" {
		logLevel = logger.Error
	} else if os.Getenv("LOG_LEVEL") == "warn" {
		logLevel = logger.Warn
	} else if os.Getenv("LOG_LEVEL") == "info" {
		logLevel = logger.Info
	}

	ignoreRecordNotFoundError := os.Getenv("IGNORE_RECORD_NOT_FOUND_ERROR") == "true"
	colorful := os.Getenv("COLORFUL") == "true"

	return &LoggerConfig{
		SlowThreshold:             slowThreshold,
		LogLevel:                  logLevel,
		IgnoreRecordNotFoundError: ignoreRecordNotFoundError,
		Colorful:                  colorful,
	}, nil
}

type DbConfig struct {
	url             string
	maxOpenConns    int
	maxIdleConns    int
	connMaxLifetime time.Duration
	connMaxIdleTime time.Duration
	loggerConfig    *LoggerConfig
}

func NewDbConfigConfig() (*DbConfig, error) {
	maxOpenConns, err := strconv.Atoi(os.Getenv("DB_MAX_OPEN_CONNS"))
	if err != nil {
		return nil, err
	}

	maxIdleConns, err := strconv.Atoi(os.Getenv("DB_MAX_IDLE_CONNS"))
	if err != nil {
		return nil, err
	}

	connMaxLifetime, err := time.ParseDuration(os.Getenv("DB_CONN_MAX_LIFETIME"))
	if err != nil {
		return nil, err
	}

	connMaxIdleTime, err := time.ParseDuration(os.Getenv("DB_CONN_MAX_IDLE_TIME"))
	if err != nil {
		return nil, err
	}

	loggerConfig, err := NewLoggerConfig()
	if err != nil {
		return nil, err
	}

	return &DbConfig{
		url:             os.Getenv("DB_URL"),
		maxOpenConns:    maxOpenConns,
		maxIdleConns:    maxIdleConns,
		connMaxLifetime: connMaxLifetime,
		connMaxIdleTime: connMaxIdleTime,
		loggerConfig:    loggerConfig,
	}, nil
}

func InitDB(conf *DbConfig) (*gorm.DB, error) {
	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             conf.loggerConfig.SlowThreshold,
			LogLevel:                  conf.loggerConfig.LogLevel,
			IgnoreRecordNotFoundError: conf.loggerConfig.IgnoreRecordNotFoundError,
			Colorful:                  conf.loggerConfig.Colorful,
		},
	)

	log.Println("InitDB: started...")
	db, err := gorm.Open(sqlite.Open(conf.url), &gorm.Config{Logger: gormLogger})
	if err != nil {
		log.Printf("InitDB: gorm.Open failed: %v", err)
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Println("InitDB: failed to get database instance")
		return nil, err
	}
	sqlDB.SetMaxOpenConns(conf.maxOpenConns)
	sqlDB.SetMaxIdleConns(conf.maxIdleConns)
	sqlDB.SetConnMaxLifetime(conf.connMaxLifetime)
	sqlDB.SetConnMaxIdleTime(conf.connMaxIdleTime)

	if err := sqlDB.Ping(); err != nil {
		log.Println("InitDB: failed to ping database")
		return nil, err
	}

	log.Println("Database connection established successfully.")
	return db, nil
}

func CloseDB(db *gorm.DB) {
	sqlDb, err := db.DB()
	if err != nil {
		log.Fatalf("error with shutdown Db %v", err)
		return
	}
	if err := sqlDb.Close(); err != nil {
		log.Fatalf("error with shutdown Db %v", err)
		return
	}
	log.Println("Success shutdown Db")
}
