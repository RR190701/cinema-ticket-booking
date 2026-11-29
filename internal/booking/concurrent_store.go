package booking

import "sync"

type ConcurrentMemoryStore struct {
	bookings map[string]Booking
	sync.RWMutex
}

//the first appropriate solution will be to use mutex since

func NewConcurrerntMemoryStore() *ConcurrentMemoryStore {
	return &ConcurrentMemoryStore{
		//go maps are not concurrent safe
		bookings: map[string]Booking{},
	}
}

func (s *ConcurrentMemoryStore) Book(b Booking) error {

	s.Lock()
	defer s.Unlock()

	key := b.MovieId + ":" + b.SeatId
	if _, exists := s.bookings[key]; exists {
		return ErrorSeatAlreadyBook
	}
	s.bookings[key] = b
	return nil
}

func (s *ConcurrentMemoryStore) ListBookings(movieId string) []Booking {

	s.RLock()
	defer s.Unlock()

	var bookings []Booking
	for _, b := range s.bookings {
		if b.MovieId == movieId {
			bookings = append(bookings, b)
		}
	}
	return bookings
	//select all the bookings from the movieId

}
