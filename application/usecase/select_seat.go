package usecase

import (
	"context"
	"rt/domain/model"
	"rt/domain/port"
)

type SelectSeatUseCase struct {
	seatRepo       port.SeatRepository
	eventPublisher port.EventPublisher
}

func NewSelectSeatUseCase(
	seatRepo port.SeatRepository,
	eventPublisher port.EventPublisher,
) *SelectSeatUseCase {
	return &SelectSeatUseCase{
		seatRepo:       seatRepo,
		eventPublisher: eventPublisher,
	}
}

type SelectSeatInput struct {
	SeatID string
	UserID string
	RoomID string
}

type SelectSeatOutput struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func (uc *SelectSeatUseCase) Execute(ctx context.Context, input SelectSeatInput) (*SelectSeatOutput, error) {

	seat, err := uc.seatRepo.FindByID(ctx, input.SeatID)
	if err != nil {
		return nil, err
	}

	if !seat.CanBeSelectedBy(input.UserID) {
		return &SelectSeatOutput{
			Success: false,
			Message: "El asiento no está disponible",
		}, nil
	}

	seat.Status = model.SeatSelected
	seat.UserID = input.UserID
	seat.Version++

	err = uc.seatRepo.UpdateWithVersion(ctx, seat)
	if err != nil {

		return &SelectSeatOutput{
			Success: false,
			Message: "El asiento fue seleccionado por otro usuario",
		}, nil
	}

	uc.eventPublisher.Publish(model.WebSocketMessage{
		Type:    model.MessageSeatUpdated,
		RoomID:  input.RoomID,
		UserID:  input.UserID,
		Payload: seat,
	})

	return &SelectSeatOutput{Success: true}, nil
}
