package booking

type Service struct {
	store BookingStore
	// In future you might want to add a logger
	//logger
}

func NewService(store BookingStore) *Service {
	return &Service{store}
}
