package usecase

import (
	"context"
	"rt/domain/model"
	"rt/domain/port"
)

type ReleaseSeatUseCase struct {
	seatRepo       port.SeatRepository
	eventPublisher port.EventPublisher
}

func NewReleaseSeatUseCase(seatRepo port.SeatRepository, eventPublisher port.EventPublisher) *ReleaseSeatUseCase {
	return &ReleaseSeatUseCase{
		seatRepo:       seatRepo,
		eventPublisher: eventPublisher,
	}
}

type ReleaseSeatInput struct {
	SeatID string
	UserID string
	RoomID string
}

type ReleaseSeatOutput struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func (uc *ReleaseSeatUseCase) Execute(ctx context.Context, input ReleaseSeatInput) (*ReleaseSeatOutput, error) {
	seat, err := uc.seatRepo.FindByID(ctx, input.SeatID)
	if err != nil {
		return nil, err
	}
	if seat == nil {
		return &ReleaseSeatOutput{Success: false, Message: "Asiento no encontrado"}, nil
	}

	if seat.Status != model.SeatSelected || seat.UserID != input.UserID {
		return &ReleaseSeatOutput{Success: false, Message: "No puedes liberar este asiento"}, nil
	}

	seat.Status = model.SeatAvailable
	seat.UserID = ""
	seat.Version++

	if err := uc.seatRepo.UpdateWithVersion(ctx, seat); err != nil {
		return &ReleaseSeatOutput{Success: false, Message: "El asiento cambió de estado"}, nil
	}

	uc.eventPublisher.Publish(model.WebSocketMessage{
		Type:    model.MessageSeatUpdated,
		RoomID:  input.RoomID,
		UserID:  input.UserID,
		Payload: seat,
	})

	return &ReleaseSeatOutput{Success: true}, nil
}
