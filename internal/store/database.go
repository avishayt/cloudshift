package store

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Store struct {
	DB     *gorm.DB
	logger *zap.Logger
}

func NewStore(dsn string, logger *zap.Logger) (*Store, error) {
	// Configure GORM logger to use zap
	gormLogger := NewGormLogger(logger.Sugar())

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	store := &Store{
		DB:     db,
		logger: logger,
	}

	return store, nil
}

func (s *Store) AutoMigrate() error {
	s.logger.Info("Running database migrations")

	// Enable UUID extension
	if err := s.DB.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"").Error; err != nil {
		return fmt.Errorf("failed to create uuid-ossp extension: %w", err)
	}

	// Run auto-migrations
	if err := s.DB.AutoMigrate(
		&Organization{},
	); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	s.logger.Info("Database migrations completed successfully")
	return nil
}

func (s *Store) HealthCheck() error {
	sqlDB, err := s.DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	return nil
}

// Custom GORM logger that integrates with zap
type GormLogger struct {
	sugar *zap.SugaredLogger
}

func NewGormLogger(sugar *zap.SugaredLogger) logger.Interface {
	return &GormLogger{sugar: sugar}
}

func (l *GormLogger) LogMode(level logger.LogLevel) logger.Interface {
	return l
}

func (l *GormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	l.sugar.Infof(msg, data...)
}

func (l *GormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	l.sugar.Warnf(msg, data...)
}

func (l *GormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	l.sugar.Errorf(msg, data...)
}

func (l *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()

	if err != nil {
		l.sugar.Errorw("SQL error",
			"sql", sql,
			"rows", rows,
			"elapsed", elapsed,
			"error", err,
		)
	} else {
		l.sugar.Debugw("SQL query",
			"sql", sql,
			"rows", rows,
			"elapsed", elapsed,
		)
	}
}