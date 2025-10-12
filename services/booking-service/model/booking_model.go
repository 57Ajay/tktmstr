package model

import (
	"time"

	"github.com/google/uuid"
)

type BOOKING_STATUS string

const (
	PENDING   BOOKING_STATUS = "pending"
	CONFIRMED BOOKING_STATUS = "confirmed"
	CANCELLED BOOKING_STATUS = "cancelled"
	FAILED    BOOKING_STATUS = "failed"
)

type Booking struct {
	ID         uuid.UUID      `db:"id" json:"id"`
	UserId     uuid.UUID      `db:"user_id" json:"user_id"`
	EventId    uuid.UUID      `db:"event_id" json:"event_id"`
	Status     BOOKING_STATUS `db:"status" json:"status"`
	TotalPrice float64        `db:"total_price" json:"total_price"`
	ExpiresAt  *time.Time     `db:"expires_at" json:"expires_at"`
	CreatedAt  time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time      `db:"updated_at" json:"updated_at"`
}

type CreateBooking struct {
	EventID    uuid.UUID      `json:"event_id" validate:"required"`
	Status     BOOKING_STATUS `json:"status" validate:"required"`
	TotalPrice float64        `json:"total_price" validate:"required"`
	ExpiresAt  time.Time      `json:"expires_at" validate:"required"`
	Seats      []string       `json:"seats" validate:"required"`
}

type MockEvent struct {
	ID        uuid.UUID `json:"event_id" validate:"required"`
	Name      string    `json:"name" validate:"required"`
	Venue     string    `json:"venue" validate:"required"`
	EventDate time.Time `json:"event_date" validate:"required"`
	Price     float64   `json:"price" validate:"required"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
