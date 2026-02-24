package port

import (
	"context"
	"rt/domain/model"
)

type SeatRepository interface {
	FindByRoom(ctx context.Context, roomID string) ([]*model.Seat, error)
	FindByID(ctx context.Context, seatID string) (*model.Seat, error)

	UpdateStatus(ctx context.Context, seatID string, status model.SeatStatus, userID string, version int) error
	BatchUpdate(ctx context.Context, seats []*model.Seat) error

	UpdateWithVersion(ctx context.Context, seat *model.Seat) error
}
