package booking

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const defaultHoldTTL = time.Minute

var (
	ErrInvalidJson      = errors.New("Invalid Json Format")
	ErrSessionNotFound  = errors.New("session not found or expired")
	ErrNotOwner         = errors.New("session belongs to another user")
	ErrAlreadyConfirmed = errors.New("seat already confirmed")
)

// holdScript claims the seat and records the session in one atomic step,
// so we never end up with a held seat that has no session (or vice versa).
// KEYS[1]=seat key, KEYS[2]=session key, ARGV[1]=booking json, ARGV[2]=ttl ms
var holdScript = redis.NewScript(`
if redis.call("SET", KEYS[1], ARGV[1], "NX", "PX", ARGV[2]) then
  redis.call("SET", KEYS[2], KEYS[1], "PX", ARGV[2])
  return 1
end
return 0
`)

type RedisStore struct {
	rdb *redis.Client
}

// the first appropriate solution will be to use mutex since
func NewRedisStore(rdb *redis.Client) *RedisStore {
	return &RedisStore{rdb: rdb}
}

func (s *RedisStore) Book(b Booking) error {
	session, err := s.Hold(b)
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

func seatKey(movieID, seatID string) string {
	return fmt.Sprintf("seat:%s:%s", movieID, seatID)
}

func sessionKey(id string) string {
	return fmt.Sprintf("session:%s", id)
}

func (s *RedisStore) Hold(b Booking) (Booking, error) {
	ctx := context.Background()
	b.ID = uuid.New().String()
	b.Status = StatusHeld
	b.ExpiresAt = time.Now().Add(defaultHoldTTL)

	val, err := json.Marshal(b) //cuz we only want to store the booking in redis, we can use json to store it as a string
	if err != nil {
		return Booking{}, ErrInvalidJson
	}

	keys := []string{seatKey(b.MovieId, b.SeatId), sessionKey(b.ID)}
	ok, err := holdScript.Run(ctx, s.rdb, keys, val, defaultHoldTTL.Milliseconds()).Int()
	if err != nil {
		return Booking{}, err
	}
	if ok == 0 {
		return Booking{}, ErrorSeatAlreadyBook
	}

	return b, nil
}

// Confirm turns a hold into a permanent booking by dropping the TTL.
func (s *RedisStore) Confirm(sessionID, userID string) (Booking, error) {
	ctx := context.Background()
	sKey, err := s.seatKeyForSession(ctx, sessionID)
	if err != nil {
		return Booking{}, err
	}

	var confirmed Booking
	err = s.rdb.Watch(ctx, func(tx *redis.Tx) error {
		b, err := ownedHold(ctx, tx, sKey, sessionID, userID)
		if err != nil {
			return err
		}
		b.Status = StatusConfirmed
		val, err := json.Marshal(b)
		if err != nil {
			return ErrInvalidJson
		}

		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.Set(ctx, sKey, val, 0) // 0 = no expiry
			pipe.Persist(ctx, sessionKey(sessionID))
			return nil
		})
		confirmed = b
		return err
	}, sKey, sessionKey(sessionID))

	if errors.Is(err, redis.TxFailedErr) {
		// the seat changed under us, e.g. the hold expired mid-confirm
		return Booking{}, ErrSessionNotFound
	}
	if err != nil {
		return Booking{}, err
	}
	return confirmed, nil
}

// Release gives up a hold before it expires. Confirmed seats can't be released.
func (s *RedisStore) Release(sessionID, userID string) error {
	ctx := context.Background()
	sKey, err := s.seatKeyForSession(ctx, sessionID)
	if err != nil {
		return err
	}

	err = s.rdb.Watch(ctx, func(tx *redis.Tx) error {
		if _, err := ownedHold(ctx, tx, sKey, sessionID, userID); err != nil {
			return err
		}
		_, err := tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.Del(ctx, sKey, sessionKey(sessionID))
			return nil
		})
		return err
	}, sKey, sessionKey(sessionID))

	if errors.Is(err, redis.TxFailedErr) {
		return ErrSessionNotFound
	}
	return err
}

func (s *RedisStore) seatKeyForSession(ctx context.Context, sessionID string) (string, error) {
	key, err := s.rdb.Get(ctx, sessionKey(sessionID)).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrSessionNotFound
	}
	return key, err
}

// ownedHold loads the seat and checks it is still held by this session and user.
func ownedHold(ctx context.Context, tx *redis.Tx, sKey, sessionID, userID string) (Booking, error) {
	val, err := tx.Get(ctx, sKey).Result()
	if errors.Is(err, redis.Nil) {
		return Booking{}, ErrSessionNotFound
	}
	if err != nil {
		return Booking{}, err
	}

	b, err := parseSession(val)
	if err != nil {
		return Booking{}, ErrInvalidJson
	}
	switch {
	case b.ID != sessionID:
		// hold expired and someone else grabbed the seat
		return Booking{}, ErrSessionNotFound
	case b.UserId != userID:
		return Booking{}, ErrNotOwner
	case b.Status == StatusConfirmed:
		return Booking{}, ErrAlreadyConfirmed
	}
	return b, nil
}
