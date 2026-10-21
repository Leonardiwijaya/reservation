package service

import (
	"context"
	"fmt"
	"reservation/internal/model"
	"reservation/internal/pagination"
	"reservation/internal/repository"
)

type BookingService struct {
	bookingRepository *repository.BookingRepository
}

func NewBookingService(bookingRepository *repository.BookingRepository) *BookingService {
	return &BookingService{
		bookingRepository: bookingRepository,
	}
}

func (s *BookingService) CreateBooking(ctx context.Context, booking *model.Booking) error {
	if booking.RoomID == "" {
		return fmt.Errorf("%w: room_id is required", ErrInvalidInput)
	}

	if booking.UserID == "" {
		return fmt.Errorf("%w: user_id is required", ErrInvalidInput)
	}

	if !booking.CheckOut.After(booking.CheckIn) {
		return fmt.Errorf("%w: check_out must be after check_in", ErrInvalidInput)
	}

	booking.Status = "pending"

	return s.bookingRepository.Create(ctx, booking)
}

func (s *BookingService) FindByID(ctx context.Context, id string, userID string) (*model.Booking, error) {
	return s.bookingRepository.FindByID(ctx, id, userID)
}

func (s *BookingService) UpdateBooking(ctx context.Context, booking *model.Booking, userID string) error {
	if booking.RoomID == "" {
		return fmt.Errorf("%w: room_id is required", ErrInvalidInput)
	}

	if booking.CheckIn.IsZero() || booking.CheckOut.IsZero() {
		return fmt.Errorf("%w: check_in and check_out are required", ErrInvalidInput)
	}

	if !booking.CheckOut.After(booking.CheckIn) {
		return fmt.Errorf("%w: check_out must be after check_in", ErrInvalidInput)
	}

	if booking.Status != "pending" &&
		booking.Status != "confirmed" &&
		booking.Status != "cancelled" {
		return fmt.Errorf("%w: invalid booking status", ErrInvalidInput)
	}

	return s.bookingRepository.Update(ctx, booking, userID)
}

func (s *BookingService) DeleteBooking(ctx context.Context, id string, userID string) error {
	if id == "" {
		return fmt.Errorf("%w: booking id is required", ErrInvalidInput)
	}

	return s.bookingRepository.Delete(ctx, id, userID)
}

func (s *BookingService) ListBookings(ctx context.Context, filter repository.BookingFilter) ([]model.Booking, pagination.Metadata, error) {
	total, err := s.bookingRepository.Count(ctx, filter)
	if err != nil {
		return nil, pagination.Metadata{}, err
	}

	bookings, err := s.bookingRepository.FindAll(
		ctx,
		filter,
	)
	if err != nil {
		return nil, pagination.Metadata{}, err
	}

	return bookings, pagination.NewMetadata(filter.Page, filter.Limit, total), nil
}
