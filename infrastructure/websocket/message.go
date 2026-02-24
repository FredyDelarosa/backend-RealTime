package websocket

import "time"

type MessageType string

const (
	SeatUpdated MessageType = "SEAT_UPDATED"
	UserJoined  MessageType = "USER_JOINED"
	UserLeft    MessageType = "USER_LEFT"
	RoomSync    MessageType = "ROOM_SYNC"
	Error       MessageType = "ERROR"
)

type Message struct {
	Type    MessageType `json:"type"`
	RoomID  string      `json:"roomId"`
	UserID  string      `json:"userId"`
	Payload interface{} `json:"payload"`
	SentAt  time.Time   `json:"sentAt"`
}

// Para enviar errores específicos
type ErrorMessage struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
