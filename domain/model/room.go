package model

import "time"

type Room struct {
	ID        string    `json:"id"`
	Movie     string    `json:"movie"`
	PosterURL string    `json:"posterUrl"`
	Time      string    `json:"time"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"createdAt"`
}

type RoomStatus struct {
	RoomID         string `json:"roomId"`
	TotalSeats     int    `json:"totalSeats"`
	AvailableSeats int    `json:"availableSeats"`
	BookedSeats    int    `json:"bookedSeats"`
}
