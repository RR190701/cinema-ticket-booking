package main

import (
	"log"
	"net/http"

	"github.com/RR190701/cinema-ticket-booking/adapter/redis"
	"github.com/RR190701/cinema-ticket-booking/internal/booking"
	"github.com/RR190701/cinema-ticket-booking/utils"
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /movies", listMovies)
	mux.Handle("GET /", http.FileServer(http.Dir("static")))
	store := booking.NewRedisStore(redis.NewClient("localhost:6379"))
	svc := booking.NewService(store)
	bookingHandler := booking.Newhandler(svc)

	mux.HandleFunc("GET /movies/{movieId}/seats", bookingHandler.ListBookings)
	mux.HandleFunc("POST /movies/{movieId}/seats/{seatId}/hold", bookingHandler.HoldSeat)
	mux.HandleFunc("PUT /sessions/{sessionId}/confirm", bookingHandler.ConfirmSession)
	mux.HandleFunc("DELETE /sessions/{sessionId}", bookingHandler.ReleaseSession)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}

}

type movieResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Rows        int    `json:"rows"`
	SeatsPerRow int    `json:"seats_per_row"`
}

var movies = []movieResponse{
	{ID: "inception", Title: "Inception", Rows: 5, SeatsPerRow: 8},
	{ID: "dune", Title: "Dune: Part Two", Rows: 4, SeatsPerRow: 6},
}

func listMovies(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, movies)
}
