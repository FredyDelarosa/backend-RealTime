package usecase

import (
	"context"
	"rt/domain/model"
	"rt/domain/port"
)

type GetRoomsUseCase struct {
	roomRepo port.RoomRepository
}

func NewGetRoomsUseCase(roomRepo port.RoomRepository) *GetRoomsUseCase {
	return &GetRoomsUseCase{roomRepo: roomRepo}
}

func (uc *GetRoomsUseCase) Execute(ctx context.Context) ([]*model.Room, error) {
	return uc.roomRepo.FindAll(ctx)
}

func (uc *GetRoomsUseCase) GetByID(ctx context.Context, roomID string) (*model.Room, error) {
	return uc.roomRepo.FindByID(ctx, roomID)
}
