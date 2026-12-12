package booking

import "time"

const (
	StatusHeld      = "held"
	StatusConfirmed = "confirmed"
)

// A booked seat, either temporarily held or confirmed.
// ID doubles as the session id handed back to the client on hold.
type Booking struct {
	ID        string
	MovieId   string
	SeatId    string
	UserId    string
	Status    string
	ExpiresAt time.Time
}

type BookingStore interface {
	Book(s Booking) error
	ListBookings(movie string) []Booking
	Hold(b Booking) (Booking, error)
	Confirm(sessionID, userID string) (Booking, error)
	Release(sessionID, userID string) error
}
