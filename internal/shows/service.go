package shows

import (
	"cinema-booking-system/internal/movies"
	"errors"
	"time"
)

type ShowService struct {
	r  repository
	ms movies.MovieService
}

func NewShowService(r repository, ms movies.MovieService) *ShowService {
	return &ShowService{r, ms}
}

var ErrNotValidShowId = errors.New("not a valid show id")
var ErrNotValidScreen = errors.New("screen not available")
var ErrNotValidDuration = errors.New("invalid duration")
var ErrInvalidLifecycle = errors.New("invalid show lifecycle")
var ErrInvalidStatus = errors.New("invalid movie status")
var ErrInvalidStartTime = errors.New("invalid start time")
var ErrShowOverlap = errors.New("show overlap")
var ErrShowNotFinishedYet = errors.New("show still running")

func (s *ShowService) ScheduleShow(id ShowID, movieID movies.MovieID, screen Screen, scheduledStartTime time.Time) (*Show, error) {
	if id == "" {
		return nil, ErrNotValidShowId
	}
	movie, err := s.ms.FindByID(movieID)
	if err != nil {
		return nil, err
	}
	if screen == "" {
		return nil, ErrNotValidScreen
	}
	if scheduledStartTime.Before(time.Now()) {
		return nil, ErrInvalidStartTime
	}

	switch movie.Status {
	case movies.StatusArchived:
		return nil, ErrInvalidLifecycle
	case movies.StatusUpcoming, movies.StatusNowPlaying:
	default:
		return nil, ErrInvalidStatus
	}
	var showDuration = movie.Duration
	var showScheduledEndTime = scheduledStartTime.Add(showDuration)
	_, err = s.IsScreenAvailable(&screen, scheduledStartTime, showScheduledEndTime)
	if err != nil {
		return nil, err
	}
	show := Show{
		Id:                 id,
		MovieId:            movieID,
		Screen:             screen,
		Duration:           showDuration,
		Status:             SCHEDULED,
		ScheduledStartTime: scheduledStartTime,
		ScheduledEndTime:   showScheduledEndTime,
		CreatedAt:          time.Now(),
	}
	err = s.r.Save(show)
	if err != nil {
		return nil, err
	}
	return &show, nil

}

func (s *ShowService) IsScreenAvailable(screen *Screen, scheduledStartTime time.Time, ScheduledEndTime time.Time) (bool, error) {

	showsByScreen, err := s.FindAllByScreen(screen)
	if err != nil {
		return false, err
	}
	for _, element := range showsByScreen {
		overlaps :=
			element.ScheduledStartTime.Before(ScheduledEndTime) && element.ScheduledEndTime.After(scheduledStartTime)

		if overlaps {
			return false, ErrShowOverlap
		}

	}
	return true, nil

}
func (s *ShowService) CloseShow(id ShowID) error {
	show, err := s.FindByID(id)
	if err != nil {
		return err
	}
	switch show.Status {
	case SCHEDULED:
		if time.Now().Before(show.ScheduledEndTime) {
			return ErrShowNotFinishedYet
		}
		show.Status = FINISHED

	case FINISHED, CANCELLED:
		return ErrInvalidLifecycle
	default:
		return ErrInvalidStatus
	}
	err = s.r.Update(*show)
	if err != nil {
		return err
	}
	return nil
}
func (s *ShowService) CancelShow(id ShowID) error {
	show, err := s.r.FindByID(id)
	if err != nil {
		return err
	}
	switch show.Status {
	case SCHEDULED:
		if !time.Now().Before(show.ScheduledStartTime) {
			return ErrShowNotFinishedYet
		}
		show.Status = CANCELLED
	case CANCELLED, FINISHED:
		return ErrInvalidLifecycle

	}
	err = s.r.Update(*show)
	if err != nil {
		return err
	}
	return nil
}
func (s *ShowService) FindAll() ([]Show, error) {
	return s.r.FindAll()
}
func (s *ShowService) FindByID(id ShowID) (*Show, error) {
	return s.r.FindByID(id)
}
func (s *ShowService) FindAllByScreen(screen *Screen) ([]Show, error) {
	return s.r.FindAllByScreen(screen)
}
