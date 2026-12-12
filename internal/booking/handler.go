package booking

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/RR190701/cinema-ticket-booking/utils"
)

type Handler struct {
	svc *Service
}

func Newhandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListBookings(w http.ResponseWriter, r *http.Request) {
	movieId := r.PathValue("movieId")
	booking := h.svc.store.ListBookings(movieId)
	seats := make([]seatInfo, 0, len(booking))

	for _, b := range booking {
		seats = append(seats, seatInfo{
			SeatID:    b.SeatId,
			UserID:    b.UserId,
			Booked:    true,
			Confirmed: b.Status == StatusConfirmed,
		})

	}
	utils.WriteJSON(w, http.StatusOK, seats)
}

func (h *Handler) HoldSeat(w http.ResponseWriter, r *http.Request) {
	userID, ok := readUserID(w, r)
	if !ok {
		return
	}

	b, err := h.svc.store.Hold(Booking{
		MovieId: r.PathValue("movieId"),
		SeatId:  r.PathValue("seatId"),
		UserId:  userID,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, toSessionResponse(b))
}

func (h *Handler) ConfirmSession(w http.ResponseWriter, r *http.Request) {
	userID, ok := readUserID(w, r)
	if !ok {
		return
	}

	b, err := h.svc.store.Confirm(r.PathValue("sessionId"), userID)
	if err != nil {
		writeError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, toSessionResponse(b))
}

func (h *Handler) ReleaseSession(w http.ResponseWriter, r *http.Request) {
	userID, ok := readUserID(w, r)
	if !ok {
		return
	}

	if err := h.svc.store.Release(r.PathValue("sessionId"), userID); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type seatInfo struct {
	SeatID    string `json:"seat_id"`
	UserID    string `json:"user_id"`
	Booked    bool   `json:"booked"`
	Confirmed bool   `json:"confirmed"`
}

type userRequest struct {
	UserID string `json:"user_id"`
}

type sessionResponse struct {
	SessionID string    `json:"session_id"`
	MovieID   string    `json:"movie_id"`
	SeatID    string    `json:"seat_id"`
	UserID    string    `json:"user_id"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at,omitzero"`
}

func toSessionResponse(b Booking) sessionResponse {
	return sessionResponse{
		SessionID: b.ID,
		MovieID:   b.MovieId,
		SeatID:    b.SeatId,
		UserID:    b.UserId,
		Status:    b.Status,
		ExpiresAt: b.ExpiresAt,
	}
}

func readUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req userRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" {
		utils.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "user_id is required"})
		return "", false
	}
	return req.UserID, true
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, ErrorSeatAlreadyBook), errors.Is(err, ErrAlreadyConfirmed):
		status = http.StatusConflict
	case errors.Is(err, ErrSessionNotFound):
		status = http.StatusNotFound
	case errors.Is(err, ErrNotOwner):
		status = http.StatusForbidden
	default:
		log.Printf("internal error: %v", err)
	}
	utils.WriteJSON(w, status, map[string]string{"error": err.Error()})
}
