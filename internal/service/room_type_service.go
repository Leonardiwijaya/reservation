package service

import (
	"context"
	"reservation/internal/model"
	"reservation/internal/pagination"
	"reservation/internal/repository"
)

type RoomTypeService struct {
	roomTypeRepository *repository.RoomTypeRepository
}

func NewRoomTypeService(roomTypeRepository *repository.RoomTypeRepository) *RoomTypeService {
	return &RoomTypeService{
		roomTypeRepository: roomTypeRepository,
	}
}

func (s *RoomTypeService) CreateRoomType(ctx context.Context, roomType *model.RoomType) error {
	if err := s.roomTypeRepository.Create(ctx, roomType); err != nil {
		return TranslateDatabaseError(err)
	}

	return nil
}

func (s *RoomTypeService) FindByID(ctx context.Context, id string) (*model.RoomType, error) {
	return s.roomTypeRepository.FindByID(ctx, id)
}

func (s *RoomTypeService) UpdateRoomType(ctx context.Context, roomType *model.RoomType) error {
	if err := s.roomTypeRepository.Update(ctx, roomType); err != nil {
		return TranslateDatabaseError(err)
	}
	return nil
}

func (s *RoomTypeService) DeleteRoomType(ctx context.Context, id string) error {
	if err := s.roomTypeRepository.Delete(ctx, id); err != nil {
		return TranslateDatabaseError(err)
	}

	return nil
}

func (s *RoomTypeService) ListRoomTypes(ctx context.Context, filter repository.RoomTypeFilter) ([]model.RoomType, pagination.Metadata, error) {
	total, err := s.roomTypeRepository.Count(ctx)
	if err != nil {
		return nil, pagination.Metadata{}, err
	}

	roomTypes, err := s.roomTypeRepository.FindAll(
		ctx,
		filter,
	)
	if err != nil {
		return nil, pagination.Metadata{}, err
	}

	return roomTypes, pagination.NewMetadata(filter.Page, filter.Limit, total), nil
}
