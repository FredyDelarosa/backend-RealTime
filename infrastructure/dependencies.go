package infrastructure

import (
	"database/sql"
	"rt/application/usecase"
	"rt/domain/port"
	"rt/infrastructure/database/mysql"
	"rt/infrastructure/http/controller"
	"rt/infrastructure/websocket"
)

type Container struct {
	RoomRepository port.RoomRepository
	SeatRepository port.SeatRepository

	CreateRoomUseCase  *usecase.CreateRoomUseCase
	SelectSeatUseCase  *usecase.SelectSeatUseCase
	GetRoomsUseCase    *usecase.GetRoomsUseCase
	GetSeatsUseCase    *usecase.GetSeatsUseCase
	ReleaseSeatUseCase *usecase.ReleaseSeatUseCase

	WebSocketHub   *websocket.Hub
	EventPublisher *websocket.EventPublisher

	RoomController      *controller.RoomController
	SeatController      *controller.SeatController
	WebSocketController *controller.WebSocketController
}

func NewContainer(db *sql.DB) *Container {

	roomRepo := mysql.NewRoomRepository(db)
	seatRepo := mysql.NewSeatRepository(db)

	hub := websocket.NewHub()
	eventPublisher := websocket.NewEventPublisher(hub)

	createRoomUseCase := usecase.NewCreateRoomUseCase(roomRepo, seatRepo)
	selectSeatUseCase := usecase.NewSelectSeatUseCase(seatRepo, eventPublisher)
	getRoomsUseCase := usecase.NewGetRoomsUseCase(roomRepo)
	getSeatsUseCase := usecase.NewGetSeatsUseCase(seatRepo)
	releaseSeatUseCase := usecase.NewReleaseSeatUseCase(seatRepo, eventPublisher)

	roomController := controller.NewRoomController(
		createRoomUseCase,
		getRoomsUseCase,
	)

	seatController := controller.NewSeatController(
		selectSeatUseCase,
		getSeatsUseCase,
		releaseSeatUseCase,
	)

	webSocketController := controller.NewWebSocketController(hub)

	return &Container{
		RoomRepository:      roomRepo,
		SeatRepository:      seatRepo,
		CreateRoomUseCase:   createRoomUseCase,
		SelectSeatUseCase:   selectSeatUseCase,
		GetRoomsUseCase:     getRoomsUseCase,
		GetSeatsUseCase:     getSeatsUseCase,
		ReleaseSeatUseCase:  releaseSeatUseCase,
		WebSocketHub:        hub,
		EventPublisher:      eventPublisher,
		RoomController:      roomController,
		SeatController:      seatController,
		WebSocketController: webSocketController,
	}
}
