package seats

import (
	"cinema-booking-system/internal/shows"
	"time"
)

type SeatsRepository interface {
	SaveSeatsBulk(seats []Seat) error
	FindAllByShow(showId shows.ShowID) ([]Seat, error)
	FindById(seatId SeatId) (*Seat, error)
	LockSeats(showID shows.ShowID, deduped []SeatId, now time.Time, ttl time.Duration) (int, error)
	UnlockSeats(showID shows.ShowID, deduped []SeatId) error
	ConfirmSeats(showID shows.ShowID, deduped []SeatId, now time.Time, ttl time.Duration) (int, error)
}
