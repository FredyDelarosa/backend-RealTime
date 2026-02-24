package controller

import "rt/domain/model"

type ErrorResponse struct {
	Error string `json:"error"`
}

type RoomsResponse struct {
	Rooms []*model.Room `json:"rooms"`
}

type RoomResponse model.Room

type SeatsResponse struct {
	Seats []*model.Seat `json:"seats"`
}

type RoomStatusResponse struct {
	RoomID      string   `json:"roomId"`
	ActiveUsers int      `json:"activeUsers"`
	Users       []string `json:"users"`
}
