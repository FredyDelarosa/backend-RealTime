package usecase

import (
	"context"
	"rt/domain/model"
	"rt/domain/port"
	"time"

	"github.com/google/uuid"
)

type CreateRoomUseCase struct {
	roomRepo port.RoomRepository
	seatRepo port.SeatRepository
}

func NewCreateRoomUseCase(
	roomRepo port.RoomRepository,
	seatRepo port.SeatRepository,
) *CreateRoomUseCase {
	return &CreateRoomUseCase{
		roomRepo: roomRepo,
		seatRepo: seatRepo,
	}
}

type CreateRoomInput struct {
	Movie       string
	PosterURL   string
	Time        string
	Price       float64
	Rows        int
	SeatsPerRow int
}

type CreateRoomOutput struct {
	Room *model.Room `json:"room"`
}

func (uc *CreateRoomUseCase) Execute(ctx context.Context, input CreateRoomInput) (*CreateRoomOutput, error) {
	room := &model.Room{
		ID:        uuid.New().String(),
		Movie:     input.Movie,
		PosterURL: input.PosterURL,
		Time:      input.Time,
		Price:     input.Price,
		CreatedAt: time.Now(),
	}

	var seats []*model.Seat
	rows := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
	for _, row := range rows[:input.Rows] {
		for num := 1; num <= input.SeatsPerRow; num++ {
			seats = append(seats, &model.Seat{
				ID:      uuid.New().String(),
				RoomID:  room.ID,
				Row:     row,
				Number:  num,
				Status:  model.SeatAvailable,
				Version: 1,
			})
		}
	}

	if err := uc.roomRepo.Create(ctx, room); err != nil {
		return nil, err
	}

	if err := uc.seatRepo.BatchUpdate(ctx, seats); err != nil {
		return nil, err
	}

	return &CreateRoomOutput{Room: room}, nil
}
