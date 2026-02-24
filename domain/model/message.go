package model

import "time"

type MessageType string

const (
	MessageSeatUpdated MessageType = "SEAT_UPDATED"
	MessageUserJoined  MessageType = "USER_JOINED"
	MessageUserLeft    MessageType = "USER_LEFT"
	MessageRoomSync    MessageType = "ROOM_SYNC"
)

type WebSocketMessage struct {
	Type    MessageType `json:"type"`
	RoomID  string      `json:"roomId"`
	UserID  string      `json:"userId"`
	Payload interface{} `json:"payload"`
	SentAt  time.Time   `json:"sentAt"`
}
