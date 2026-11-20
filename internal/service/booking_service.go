package service

import (
	"context"
	"errors"
	"fmt"
	"reservation/internal/model"
	"reservation/internal/pagination"
	"reservation/internal/repository"
	"reservation/internal/response"
	"time"
)

type BookingService struct {
	bookingRepository *repository.BookingRepository
}

func NewBookingService(bookingRepository *repository.BookingRepository) *BookingService {
	return &BookingService{
		bookingRepository: bookingRepository,
	}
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

func (s *BookingService) FindByID(ctx context.Context, id string, userID string) (*response.BookingDetail, error) {
	return s.bookingRepository.FindByID(ctx, id, userID)
}

func (s *BookingService) CreateBooking(ctx context.Context, booking *model.Booking, paymentMethod string) error {
	if !booking.CheckOut.After(booking.CheckIn) {
		return fmt.Errorf("%w: check_out must be after check_in", ErrInvalidInput)
	}

	expiresAt := time.Now().Add(15 * time.Minute)
	booking.ExpiresAt = &expiresAt

	if err := s.bookingRepository.Create(ctx, booking, paymentMethod); err != nil {
		return TranslateDatabaseError(err)
	}

	return nil
}

func (s *BookingService) UpdateBooking(ctx context.Context, booking *model.Booking, userID string) error {
	if !booking.CheckOut.After(booking.CheckIn) {
		return fmt.Errorf("%w: check_out must be after check_in", ErrInvalidInput)
	}

	if err := s.bookingRepository.Update(ctx, booking, userID); err != nil {
		if errors.Is(err, repository.ErrBookingNotReschedulable) {
			return fmt.Errorf("%w: booking cannot be rescheduled", ErrInvalidInput)
		}

		return TranslateDatabaseError(err)
	}

	return nil
}

func (s *BookingService) DeleteBooking(ctx context.Context, id string, userID string) error {
	if err := s.bookingRepository.Delete(ctx, id, userID); err != nil {
		return TranslateDatabaseError(err)
	}

	return nil
}

func (s *BookingService) CancelBooking(ctx context.Context, id string, userID string) error {
	if err := s.bookingRepository.CancelBooking(ctx, id, userID); err != nil {
		return TranslateDatabaseError(err)
	}

	return nil
}

func (s *BookingService) CancelBookingByAdmin(ctx context.Context, id string) error {
	if err := s.bookingRepository.CancelBookingByAdmin(ctx, id); err != nil {
		if errors.Is(err, repository.ErrInvalidBookingStatusTransition) {
			return fmt.Errorf("%w: booking cannot be cancelled", ErrInvalidInput)
		}

		return TranslateDatabaseError(err)
	}

	return nil
}

func (s *BookingService) ExpirePendingBookings(ctx context.Context) (int64, error) {
	expiredCount, err := s.bookingRepository.ExpirePendingBookings(ctx)
	if err != nil {
		return 0, TranslateDatabaseError(err)
	}

	return expiredCount, nil
}

func (s *BookingService) CompleteBookings(ctx context.Context) (int64, error) {
	completedCount, err := s.bookingRepository.CompleteBookings(ctx)
	if err != nil {
		return 0, TranslateDatabaseError(err)
	}

	return completedCount, nil
}
