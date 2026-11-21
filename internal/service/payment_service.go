package service

import (
	"context"
	"errors"
	"reservation/internal/model"
	"reservation/internal/pagination"
	"reservation/internal/repository"
	"time"
)

type PaymentService struct {
	paymentRepository *repository.PaymentRepository
}

func NewPaymentService(paymentRepository *repository.PaymentRepository) *PaymentService {
	return &PaymentService{
		paymentRepository: paymentRepository,
	}
}

func (s *PaymentService) GetPayments(ctx context.Context, filter repository.PaymentFilter) ([]model.Payment, pagination.Metadata, error) {
	payments, err := s.paymentRepository.FindAll(ctx, filter)
	if err != nil {
		return nil, pagination.Metadata{}, err
	}

	total, err := s.paymentRepository.Count(ctx, filter)
	if err != nil {
		return nil, pagination.Metadata{}, err
	}

	return payments, pagination.NewMetadata(filter.Page, filter.Limit, total), nil
}

func (s *PaymentService) GetPaymentByID(ctx context.Context, id string, userID string) (*model.Payment, error) {
	payment, err := s.paymentRepository.FindByID(ctx, id, userID)
	if err != nil {
		return nil, TranslateDatabaseError(err)
	}

	return payment, nil
}

func (s *PaymentService) Pay(ctx context.Context, id string, userID string) error {
	if err := s.paymentRepository.Pay(ctx, id, userID); err != nil {
		if errors.Is(err, repository.ErrPaymentNotPayable) {
			return &AppError{
				Code:    ErrConflict,
				Message: "payment is not payable",
			}
		}

		return TranslateDatabaseError(err)
	}

	return nil
}

func (s *PaymentService) GetAllPayments(ctx context.Context, filter repository.PaymentFilter) ([]model.Payment, pagination.Metadata, error) {
	payments, err := s.paymentRepository.AdminFindAll(ctx, filter)
	if err != nil {
		return nil, pagination.Metadata{}, TranslateDatabaseError(err)
	}

	total, err := s.paymentRepository.AdminCount(ctx, filter)
	if err != nil {
		return nil, pagination.Metadata{}, TranslateDatabaseError(err)
	}

	return payments, pagination.NewMetadata(filter.Page, filter.Limit, total), nil
}

func (s *PaymentService) AdminGetPaymentByID(ctx context.Context, id string) (*model.Payment, error) {
	payment, err := s.paymentRepository.AdminFindByID(ctx, id)
	if err != nil {
		return nil, TranslateDatabaseError(err)
	}

	return payment, nil
}

func (s *PaymentService) Refund(ctx context.Context, paymentID, adminID string) error {
	if err := s.paymentRepository.Refund(ctx, paymentID, adminID); err != nil {
		if errors.Is(err, repository.ErrPaymentNotRefundable) {
			return &AppError{
				Code:    ErrConflict,
				Message: "payment is not refundable",
			}
		}

		return TranslateDatabaseError(err)
	}

	return nil
}

func (s *PaymentService) GetSummary(ctx context.Context, startDate, endDate string) (*repository.PaymentSummary, error) {
	if startDate != "" && endDate != "" {
		start, err := time.Parse("2006-01-02", startDate)
		if err != nil {
			return nil, ErrInvalidInput
		}

		end, err := time.Parse("2006-01-02", endDate)
		if err != nil {
			return nil, ErrInvalidInput
		}

		if start.After(end) {
			return nil, ErrInvalidInput
		}
	}

	summary, err := s.paymentRepository.GetSummary(ctx, startDate, endDate)
	if err != nil {
		return nil, TranslateDatabaseError(err)
	}

	return summary, nil
}

func (s *PaymentService) GetReconciliation(ctx context.Context) ([]repository.PaymentReconciliation, error) {
	reconciliations, err := s.paymentRepository.GetReconciliation(ctx)
	if err != nil {
		return nil, TranslateDatabaseError(err)
	}

	return reconciliations, nil
}
