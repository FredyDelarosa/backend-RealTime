package model

type SeatStatus string

const (
	SeatAvailable SeatStatus = "AVAILABLE"
	SeatSelected  SeatStatus = "SELECTED"
	SeatBooked    SeatStatus = "BOOKED"
)

type Seat struct {
	ID      string     `json:"id"`
	RoomID  string     `json:"roomId"`
	Row     string     `json:"row"`
	Number  int        `json:"number"`
	Status  SeatStatus `json:"status"`
	UserID  string     `json:"userId,omitempty"`
	Version int        `json:"version"`
}

type SeatPosition struct {
	Row    string
	Number int
}

func (s Seat) GetPosition() SeatPosition {
	return SeatPosition{Row: s.Row, Number: s.Number}
}

func (s Seat) CanBeSelectedBy(userID string) bool {
	return s.Status == SeatAvailable ||
		(s.Status == SeatSelected && s.UserID == userID)
}
