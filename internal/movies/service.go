package movies

import (
	"errors"
	"strings"
	"time"
)

type MovieService struct {
	r Repository
}

func NewMovieService(r Repository) *MovieService {
	return &MovieService{r}
}

var ErrInvalidMovieID = errors.New("invalid movie id")
var ErrInvalidTitle = errors.New("invalid movie title")
var ErrInvalidDuration = errors.New("invalid movie duration")
var ErrInvalidStatus = errors.New("invalid movie status")
var ErrInvalidLifecycle = errors.New("invalid movie lifecycle")
var ErrInvalidReleaseTime = errors.New("invalid Release time")
var ErrMovieNotFound = errors.New("movie not found")

func (s *MovieService) CreateMovie(id MovieID, title string, duration time.Duration,
	description string, releasedAt time.Time) (*Movie, error) {
	// --- minimal structural invariants ---
	if strings.TrimSpace(string(id)) == "" {
		return nil, ErrInvalidMovieID
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, ErrInvalidTitle
	}
	if duration < 0 {
		return nil, ErrInvalidDuration
	}
	if releasedAt.Before(time.Now()) {
		return nil, ErrInvalidReleaseTime
	}
	m := Movie{
		ID:          id,
		Title:       title,
		Duration:    duration,
		Description: description,
		CreatedAt:   time.Now(),
		ReleasedAt:  releasedAt,
		Status:      StatusUpcoming,
	}
	err := s.r.Save(m)
	if err != nil {
		return nil, err
	}
	return &m, nil
}
func (s *MovieService) ReleaseMovie(id MovieID) (*Movie, error) {
	var movie, err = s.r.FindByID(id)
	if err != nil {
		return nil, err
	}
	switch movie.Status {
	case StatusUpcoming:
		movie.ReleasedAt = time.Now()
		movie.Status = StatusNowPlaying
		err := s.r.Update(*movie)
		if err != nil {
			return nil, err
		}
	case StatusNowPlaying:
		return nil, ErrInvalidLifecycle
	case StatusArchived:
		return nil, ErrInvalidLifecycle

	}
	return movie, nil

}
func (s *MovieService) ArchiveMovie(id MovieID) (*Movie, error) {
	var movie, err = s.r.FindByID(id)
	if err != nil {
		return nil, err
	}
	switch movie.Status {
	case StatusUpcoming:
		movie.Status = StatusArchived
		err = s.r.Update(*movie)
		if err != nil {
			return nil, err
		}
	case StatusNowPlaying:
		movie.Status = StatusArchived
		err = s.r.Update(*movie)
		if err != nil {
			return nil, err
		}
	case StatusArchived:
		return nil, ErrInvalidLifecycle

	}
	return movie, nil

}

func (s *MovieService) FindByID(id MovieID) (*Movie, error) {
	if strings.TrimSpace(string(id)) == "" {
		return nil, ErrInvalidMovieID
	}
	return s.r.FindByID(id)
}
func (s *MovieService) FindAll(status *Status) ([]Movie, error) {
	return s.r.FindAll(status)
}
