package websocket

import (
	"rt/domain/model"
	"time"
)

type EventPublisher struct {
	hub *Hub
}

func NewEventPublisher(hub *Hub) *EventPublisher {
	return &EventPublisher{hub: hub}
}

func (ep *EventPublisher) Publish(event interface{}) {
	switch msg := event.(type) {
	case Message:
		msg.SentAt = time.Now()
		ep.hub.Broadcast <- msg
	case model.WebSocketMessage:
		ep.hub.Broadcast <- Message{
			Type:    MessageType(msg.Type),
			RoomID:  msg.RoomID,
			UserID:  msg.UserID,
			Payload: msg.Payload,
			SentAt:  time.Now(),
		}
	}
}

func (ep *EventPublisher) PublishToUser(userID string, event interface{}) {

}

func (ep *EventPublisher) PublishToRoom(roomID string, event interface{}) {
	switch msg := event.(type) {
	case Message:
		msg.RoomID = roomID
		msg.SentAt = time.Now()
		ep.hub.Broadcast <- msg
	case model.WebSocketMessage:
		ep.hub.Broadcast <- Message{
			Type:    MessageType(msg.Type),
			RoomID:  roomID,
			UserID:  msg.UserID,
			Payload: msg.Payload,
			SentAt:  time.Now(),
		}
	}
}
