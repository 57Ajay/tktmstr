package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type BookingRepository struct {
	*DBRepository
}

func NewBookingRepository(psql_pool *pgxpool.Pool, redis_conn *redis.Client) *BookingRepository {
	return &BookingRepository{
		DBRepository: NewDBRepository(psql_pool, redis_conn),
	}
}
