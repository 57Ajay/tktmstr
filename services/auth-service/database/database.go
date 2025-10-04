package database

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type DB struct {
	PSQL *pgxpool.Pool
}

func NewPostgresConnection(dsn string) (*pgxpool.Pool, error) {
	conf, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse postgres dsn: %w", err)
	}
	conf.MaxConns = 25
	conf.MinConns = 5
	conf.MaxConnLifetime = 5 * time.Minute
	conf.HealthCheckPeriod = 30 * time.Second

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dbpool, err := pgxpool.NewWithConfig(ctx, conf)
	if err != nil {
		return nil, fmt.Errorf("failed to create postgres pool: %w", err)
	}

	if err := dbpool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	fmt.Println("Successfully connected to PostgreSQL")
	return dbpool, nil
}

func NewDatabase(postgresDS string) (*DB, error) {
	psqlDB, err := NewPostgresConnection(postgresDS)
	if err != nil {
		return nil, err
	}

	return &DB{
		PSQL: psqlDB,
	}, nil
}

func (db *DB) Close() error {
	var err error
	db.PSQL.Close()
	return err
}
