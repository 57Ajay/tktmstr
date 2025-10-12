package model

import (
	"time"

	"github.com/google/uuid"
)

type Ticket struct {
	ID         uuid.UUID `db:"id" json:"id"`
	BookingId  uuid.UUID `db:"booking_id" json:"booking_id"`
	SeatNumber string    `db:"seat_number" json:"seat_number"`
	Price      float64   `db:"price" json:"price"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
}
