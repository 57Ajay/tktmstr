package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var (
	ErrNotFound              = errors.New("Value not found in Redis")
	ErrExistenceCheckFailure = errors.New("Key Existence check failed")
)

type DBRepository struct {
	PsqlDBPool *pgxpool.Pool
	RedisConn  *redis.Client
}

func NewDBRepository(psql_pool *pgxpool.Pool, redis_conn *redis.Client) *DBRepository {
	return &DBRepository{
		PsqlDBPool: psql_pool,
		RedisConn:  redis_conn,
	}
}

func (d *DBRepository) GetCache(ctx context.Context, key string) (string, error) {
	val, err := d.RedisConn.Get(ctx, key).Result()
	if err != nil {
		return "", ErrNotFound
	}
	return val, nil
}

func (d *DBRepository) SetCache(ctx context.Context, key string, value any, expiration time.Duration) error {
	return d.RedisConn.Set(ctx, key, value, expiration).Err()
}

func (d *DBRepository) DeleteCache(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return d.RedisConn.Del(ctx, keys...).Err()
}

func (d *DBRepository) Exists(ctx context.Context, key string) (bool, error) {
	exists, err := d.RedisConn.Exists(ctx, key).Result()
	if err != nil {
		return true, ErrExistenceCheckFailure
	}
	if exists > 0 {
		return true, nil
	}
	return false, nil
}

func (d *DBRepository) Lock(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	return d.RedisConn.SetNX(ctx, "lock:"+key, "1", expiration).Result()
}

func (d *DBRepository) Unlock(ctx context.Context, key string) error {
	return d.RedisConn.Del(ctx, "lock:"+key).Err()
}

func (d *DBRepository) IncrementCounter(ctx context.Context, key string, increment int64) (int64, error) {
	return d.RedisConn.IncrBy(ctx, key, increment).Result()
}

func (d *DBRepository) Iterator(ctx context.Context, cursor uint64, match string, count int64) *redis.ScanIterator {
	iter := d.RedisConn.Scan(ctx, cursor, match, count).Iterator()
	return iter
}
