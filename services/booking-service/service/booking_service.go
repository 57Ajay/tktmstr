package service

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/57ajay/tktmstr/services/booking-service/config"
	"github.com/57ajay/tktmstr/services/booking-service/model"
	"github.com/57ajay/tktmstr/services/booking-service/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type BookingService struct {
	BookingRepository *repository.BookingRepository
	config            *config.Config
	InventoryClient
	PaymentClient
}

func NewBookingService(psql_pool *pgxpool.Pool, redis_conn *redis.Client, cfg *config.Config, invClient InventoryClient, payClient PaymentClient) *BookingService {
	return &BookingService{
		BookingRepository: repository.NewBookingRepository(psql_pool, redis_conn),
		config:            cfg,
		InventoryClient:   invClient,
		PaymentClient:     payClient,
	}
}

// as i do not have all the services let's mock em
type InventoryClient interface {
	ReserveSeats(ctx context.Context, eventID uuid.UUID, seats []string, bookingID uuid.UUID) error
}

type PaymentClient interface {
	InitiatePayment(ctx context.Context, userID uuid.UUID, amount float64, bookingID uuid.UUID) error
}

type MockInventoryClient struct{}

func (m *MockInventoryClient) ReserveSeats(ctx context.Context, eventID uuid.UUID, seats []string, bookingID uuid.UUID) error {
	log.Printf("Request received to reserve seats %v for Event %s (Booking: %s)", seats, eventID, bookingID)
	time.Sleep(200 * time.Millisecond)
	log.Printf("\nSeats successfully reserved.\n")
	return nil
}

type MockPaymentClient struct{}

func (m *MockPaymentClient) InitiatePayment(ctx context.Context, userID uuid.UUID, amount float64, bookingID uuid.UUID) error {
	log.Printf("Request received to charge user %s the amount of %.2f (Booking: %s)", userID, amount, bookingID)
	time.Sleep(300 * time.Millisecond)
	log.Printf("\nPayment process initiated.\n")
	return nil
}

// ---------------------------------------------------------------------------------------------------------------------------
// MAIN LOGIC NOW

func (s *BookingService) CreateBooking(ctx context.Context, userID uuid.UUID, req *model.CreateBooking) (*model.Booking, error) {
	event, err := s.BookingRepository.GetMockEventByID(ctx, req.EventID) // Using the mock event table ( already created them in db)
	if err != nil {
		return nil, errors.New("invalid event specified")
	}

	totalPrice := event.Price * float64(len(req.Seats))
	expiryTime := time.Now().Add(15 * time.Minute)

	newBooking := &model.Booking{
		UserId:     userID,
		EventId:    req.EventID,
		Status:     "pending",
		TotalPrice: totalPrice,
		ExpiresAt:  &expiryTime,
	}
}
