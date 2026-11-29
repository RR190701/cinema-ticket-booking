package booking

import "errors"

var (
	ErrorSeatAlreadyBook = errors.New("Seat already booked!!")
)

type MemoryStore struct {
	bookings map[string]Booking
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		//go maps are not concurrent safe
		bookings: map[string]Booking{},
	}
}

func (s *MemoryStore) Book(b Booking) error {
	key := b.MovieId + ":" + b.SeatId
	if _, exists := s.bookings[key]; exists {
		return ErrorSeatAlreadyBook
	}
	s.bookings[key] = b
	return nil
}

func (s *MemoryStore) ListBookings(movieId string) []Booking {

	var bookings []Booking
	for _, b := range s.bookings {
		if b.MovieId == movieId {
			bookings = append(bookings, b)
		}
	}
	return bookings
	//select all the bookings from the movieId

}
