package shows

import (
	"cinema-booking-system/internal/movies"
	"time"
)

type ShowID string
type Status string

const (
	SCHEDULED Status = "scheduled"
	CANCELLED Status = "cancelled"
	FINISHED  Status = "finished"
)

type Screen string

const (
	SCREEN1 Screen = "screen1"
	SCREEN2 Screen = "screen2"
)

type Show struct {
	Id                 ShowID         `json:"id"`
	MovieId            movies.MovieID `json:"movie_id"`
	Screen             Screen         `json:"screen"`
	Duration           time.Duration  `json:"duration"`
	Status             Status         `json:"status"`
	ScheduledStartTime time.Time      `json:"scheduled_start_time"`
	ScheduledEndTime   time.Time      `json:"scheduled_end_time"`
	CreatedAt          time.Time      `json:"created_at"`
}
