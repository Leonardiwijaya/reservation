package worker

import (
	"context"
	"log"
	"time"

	"reservation/internal/service"
)

type BookingWorker struct {
	bookingService *service.BookingService
}

func NewBookingWorker(bookingService *service.BookingService) *BookingWorker {
	return &BookingWorker{
		bookingService: bookingService,
	}
}

func (w *BookingWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			// Expire pending bookings
			expiredCount, err := w.bookingService.ExpirePendingBookings(ctx)
			if err != nil {
				log.Printf("failed to expire pending bookings: %v", err)
			} else if expiredCount > 0 {
				log.Printf("expired %d pending bookings", expiredCount)
			}

			if ctx.Err() != nil {
				return
			}

			// Complete confirmed bookings
			completedCount, err := w.bookingService.CompleteBookings(ctx)
			if err != nil {
				log.Printf("failed to complete bookings: %v", err)
			} else if completedCount > 0 {
				log.Printf("completed %d bookings", completedCount)
			}
		}
	}
}
