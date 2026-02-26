package usecase

import (
	"context"
	"fmt"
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
	if input.Rows <= 0 {
		return nil, fmt.Errorf("rows must be greater than 0")
	}

	if input.SeatsPerRow <= 0 {
		return nil, fmt.Errorf("seatsPerRow must be greater than 0")
	}

	room := &model.Room{
		ID:        uuid.New().String(),
		Movie:     input.Movie,
		PosterURL: input.PosterURL,
		Time:      input.Time,
		Price:     input.Price,
		CreatedAt: time.Now(),
	}

	seats := make([]*model.Seat, 0, input.Rows*input.SeatsPerRow)
	rows := generateRowLabels(input.Rows)
	for _, row := range rows {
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

func generateRowLabels(total int) []string {
	labels := make([]string, 0, total)

	for i := 0; i < total; i++ {
		labels = append(labels, indexToRowLabel(i))
	}

	return labels
}

func indexToRowLabel(index int) string {
	label := ""
	for index >= 0 {
		remainder := index % 26
		label = string(rune('A'+remainder)) + label
		index = (index / 26) - 1
	}

	return label
}
