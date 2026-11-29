package booking

import "time"

// A confirmed booked seat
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
}
