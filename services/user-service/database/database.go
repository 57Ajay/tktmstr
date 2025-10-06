package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type DB struct {
	PSQL  *pgxpool.Pool
	REDIS *redis.Client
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

func NewRedisConn(addr, password string, db int) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,

		PoolSize:     10,
		MinIdleConns: 3,
		MaxRetries:   3,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	fmt.Println("Successfully connected to Redis")
	return client, nil
}

func NewDatabase(postgresDS string, redisAddr, redisPasword string, redisDB int) (*DB, error) {
	psqlDB, err := NewPostgresConnection(postgresDS)
	if err != nil {
		return nil, err
	}

	redisConn, err := NewRedisConn(redisAddr, redisPasword, redisDB)
	if err != nil {
		psqlDB.Close()
		return nil, err
	}

	return &DB{
		PSQL:  psqlDB,
		REDIS: redisConn,
	}, nil
}

func (db *DB) Close() error {
	var err error
	db.PSQL.Close()
	if err := db.REDIS.Close(); err != nil {
		return fmt.Errorf("failed to close redis connection: %w", err)
	}
	return err
}
