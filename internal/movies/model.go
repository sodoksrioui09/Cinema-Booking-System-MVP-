package movies

import "time"

type MovieID string
type Status string

const (
	StatusUpcoming   Status = "upcoming"
	StatusNowPlaying Status = "now_playing"
	StatusArchived   Status = "archived"
)

// Movie  model
type Movie struct {
	ID          MovieID       `json:"id"`
	Title       string        `json:"title"`
	Duration    time.Duration `json:"duration"`
	Description string        `json:"description"`
	Status      Status        `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
	ReleasedAt  time.Time     `json:"released_at"`
}
