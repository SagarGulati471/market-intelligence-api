package db

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DBConfig struct {
	DBHost     string
	DBUser     string
	DBPassword string
	DBName     string
	DBPort     string
	DBTIMEZONE string
}

type DBWrapper struct {
	DB     *pgxpool.Pool // postgresql database connection
	config DBConfig
	logger *slog.Logger
}

func NewDBWrapper(logger *slog.Logger, dbConfig DBConfig) *DBWrapper {
	// Initialize and return your DB connection here
	return &DBWrapper{
		DB:     nil,
		config: dbConfig,
		logger: logger,
	}

}
func (db *DBWrapper) Connect() error {
	// Implement your DB connection logic here
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=%s", db.config.DBHost, db.config.DBUser, db.config.DBPassword, db.config.DBName, db.config.DBPort, db.config.DBTIMEZONE)
	var err error
	ctx := context.Background()

	db.DB, err = pgxpool.New(ctx, dsn)
	if err != nil {
		db.logger.Error("Failed to connect to the database", "error", err)
		return err
	}

	// Check the connection
	err = db.DB.Ping(ctx)
	if err != nil {
		db.logger.Error("Failed to ping the database", "error", err)
		return err
	}
	return nil
}

func (db *DBWrapper) Close() error {
	// To be implemented: close the database connection
	db.DB.Close()
	return nil
}

func (db *DBWrapper) ExecuteQuery(query string, args ...interface{}) (interface{}, error) {
	// To be implemented
	return nil, nil
}

func (db *DBWrapper) Fetch(query string, args ...interface{}) (interface{}, error) {
	// To be implemented
	return nil, nil
}
