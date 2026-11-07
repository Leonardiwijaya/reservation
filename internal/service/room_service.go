package service

import (
	"context"
	"fmt"
	"reservation/internal/model"
	"reservation/internal/pagination"
	"reservation/internal/repository"
	"time"
)

type RoomService struct {
	roomRepository *repository.RoomRepository
}

func NewRoomService(roomRepository *repository.RoomRepository) *RoomService {
	return &RoomService{
		roomRepository: roomRepository,
	}
}

func (s *RoomService) CreateRoom(ctx context.Context, room *model.Room) error {
	if err := s.roomRepository.Create(ctx, room); err != nil {
		return TranslateDatabaseError(err)
	}

	return nil
}

func (s *RoomService) FindByID(ctx context.Context, id string) (*model.Room, error) {
	return s.roomRepository.FindByID(ctx, id)
}

func (s *RoomService) UpdateRoom(ctx context.Context, room *model.Room) error {
	if err := s.roomRepository.Update(ctx, room); err != nil {
		return TranslateDatabaseError(err)
	}

	return nil
}

func (s *RoomService) DeleteRoom(ctx context.Context, id string) error {
	if err := s.roomRepository.Delete(ctx, id); err != nil {
		return TranslateDatabaseError(err)
	}

	return nil
}

func (s *RoomService) ListRooms(ctx context.Context, filter repository.RoomFilter) ([]model.Room, pagination.Metadata, error) {
	total, err := s.roomRepository.Count(ctx)
	if err != nil {
		return nil, pagination.Metadata{}, err
	}

	rooms, err := s.roomRepository.FindAll(
		ctx,
		filter,
	)
	if err != nil {
		return nil, pagination.Metadata{}, err
	}

	return rooms, pagination.NewMetadata(filter.Page, filter.Limit, total), nil
}

func (s *RoomService) CheckAvailibility(ctx context.Context, id string, checkIn time.Time, checkOut time.Time) (bool, error) {
	if !checkOut.After(checkIn) {
		return false, fmt.Errorf("%w: check_out must be after check_in", ErrInvalidInput)
	}

	available, err := s.roomRepository.CheckAvailibility(ctx, id, checkIn, checkOut)

	if err != nil {
		return false, TranslateDatabaseError(err)
	}

	return available, nil
}
