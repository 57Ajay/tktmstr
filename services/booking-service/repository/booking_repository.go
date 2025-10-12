package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/57ajay/tktmstr/services/booking-service/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

func (r *BookingRepository) CreateBookingWithTickets(ctx context.Context, booking *model.Booking, tickets []*model.Ticket) error {
	tx, err := r.PsqlDBPool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	bookingQuery := `INSERT INTO booking(
		user_id, event_id, status, total_price, expires_at
	) VALUES (
		$1, $2, $3, $4, $5
	) RETURNING id, created_at, updated_at
	`
	err = tx.QueryRow(ctx, bookingQuery, booking.UserId, booking.EventId, booking.Status, booking.TotalPrice, booking.ExpiresAt).Scan(&booking.ID, &booking.CreatedAt, &booking.UpdatedAt)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			return fmt.Errorf("postgres error creating booking: %s (detail: %s)", pgErr.Message, pgErr.Detail)
		}
		return fmt.Errorf("failed to create booking: %w", err)
	}
	fmt.Printf("Booking created within transaction with temp ID: %s\n", booking.ID)

	ticketQuery := `INSERT INTO tickets(booking_id, seat_number, price)
                    VALUES ($1, $2, $3)`

	for _, ticket := range tickets {
		_, err := tx.Exec(ctx, ticketQuery, booking.ID, ticket.SeatNumber, ticket.Price)
		if err != nil {
			return fmt.Errorf("failed to create ticket for seat %s: %w", ticket.SeatNumber, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *BookingRepository) GetMockEventByID(ctx context.Context, eventId uuid.UUID) (*model.MockEvent, error) {
	query := `
		SELECT id, name, venue, event_date, price, created_at, updated_at
		FROM mock_event
		WHERE id = $1;
	`

	row := r.PsqlDBPool.QueryRow(ctx, query, eventId)

	event := &model.MockEvent{}

	err := row.Scan(
		&event.ID,
		&event.Name,
		&event.Venue,
		&event.EventDate,
		&event.Price,
		&event.CreatedAt,
		&event.UpdatedAt,
	)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			return nil, fmt.Errorf("postgres error fetching event: %s (detail: %s)", pgErr.Message, pgErr.Detail)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("event not found")
		}
		return nil, fmt.Errorf("failed to fetch event: %w", err)
	}

	return event, nil
}
