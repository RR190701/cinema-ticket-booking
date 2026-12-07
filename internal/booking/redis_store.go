package booking

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"
	"uuid"

	"github.com/redis/go-redis/v9"
)

const defaultHoldTTL = time.Minute

var (
	ErrInvalidJson = errors.New("Invalid Json Format")
)

type RedisStore struct {
	rdb *redis.Client
}

// the first appropriate solution will be to use mutex since
func NewRedisStore(rdb *redis.Client) *RedisStore {
	return &RedisStore{rdb: rdb}
}

func (s *RedisStore) Book(b Booking) error {
	session, err := s.hold(b)
	if err != nil {
		return err
	}

	log.Printf("Session booked %v", session)

	return nil
}

func (s *RedisStore) ListBookings(movieID string) []Booking {
	pattern := fmt.Sprintf("seat:%s:*", movieID)
	var sessions []Booking

	ctx := context.Background()

	iter := s.rdb.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		val, err := s.rdb.Get(ctx, iter.Val()).Result()
		if err != nil {
			continue
		}
		session, err := parseSession(val)
		if err != nil {
			continue
		}
		sessions = append(sessions, session)
	}

	return sessions
}

func parseSession(val string) (Booking, error) {
	var data Booking
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return Booking{}, err
	}
	return Booking{
		ID:      data.ID,
		MovieId: data.MovieId,
		SeatId:  data.SeatId,
		UserId:  data.UserId,
		Status:  data.Status,
	}, nil
}

func sessionKey(id string) string {
	return fmt.Sprintf("session:%s", id)
}

func (s *RedisStore) hold(b Booking) (Booking, error) {
	id := uuid.New().String()
	now := time.Now()
	ctx := context.Background()
	key := b.MovieId + ":" + b.SeatId
	b.ID = id
	val, err := json.Marshal(b) //cuz we only want to store the booking in redis, we can use json to store it as a string

	if err != nil {
		return Booking{}, ErrInvalidJson
	}

	res := s.rdb.SetArgs(ctx, key, val, redis.SetArgs{
		Mode: "NX",
		TTL:  defaultHoldTTL,
	})

	if !(res.Val() == "OK") {
		return Booking{}, ErrorSeatAlreadyBook
	}

	s.rdb.Set(ctx, sessionKey(id), key, defaultHoldTTL)

	return Booking{
		ID:        id,
		MovieId:   b.MovieId,
		SeatId:    b.SeatId,
		UserId:    b.UserId,
		Status:    "held",
		ExpiresAt: now.Add(defaultHoldTTL),
	}, nil
}
