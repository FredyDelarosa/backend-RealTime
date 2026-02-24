package port

type EventPublisher interface {
	Publish(event interface{})
	PublishToUser(userID string, event interface{})
	PublishToRoom(roomID string, event interface{})
}
