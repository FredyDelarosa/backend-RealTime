package usecase

import (
	"context"
	"rt/domain/model"
	"rt/domain/port"
)

type GetSeatsUseCase struct {
	seatRepo port.SeatRepository
}

func NewGetSeatsUseCase(seatRepo port.SeatRepository) *GetSeatsUseCase {
	return &GetSeatsUseCase{seatRepo: seatRepo}
}

func (uc *GetSeatsUseCase) Execute(ctx context.Context, roomID string) ([]*model.Seat, error) {
	return uc.seatRepo.FindByRoom(ctx, roomID)
}
