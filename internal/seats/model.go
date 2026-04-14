package seats

import (
	"cinema-booking-system/internal/shows"
	"time"
)

type SeatId string

type Status string

const (
	StatusAvailable Status = "available"
	StatusLocked    Status = "locked"
	StatusBooked    Status = "booked"
)

type Seat struct {
	SeatId   SeatId       `json:"seat_id"`
	ShowId   shows.ShowID `json:"show_id"`
	Status   Status       `json:"status"`
	Position string       `json:"position"`
	LockedAt time.Time    `json:"locked_at"`
	BookedAt time.Time    `json:"booked_at"`
}
