package seats

import (
	"cinema-booking-system/internal/config"
	"cinema-booking-system/internal/shows"
	"errors"
	"strconv"

	"github.com/google/uuid"

	"time"
)

type SeatsService struct {
	r             SeatsRepository
	showService   shows.ShowService
	screensConfig config.ScreensConfig
	lockTTL       time.Duration
}

func NewSeatsService(r SeatsRepository, showService shows.ShowService, screensConfig config.ScreensConfig, lockTTL time.Duration) *SeatsService {
	return &SeatsService{r, showService, screensConfig, lockTTL}
}

var ErrSeatsAlreadyExist = errors.New("seats already exit")
var ErrInvalidScreen = errors.New("invalid screen")
var ErrInvalidShowStatus = errors.New("invalid show status")
var ErrNoSeatsProvided = errors.New("no seats provided")
var ErrSeatsNotAvailable = errors.New("seats not available")

func (s *SeatsService) SeatsExistForShow(showId shows.ShowID) (bool, error) {
	seats, err := s.FindAllByShow(showId)
	if err != nil {
		return false, err
	}
	if len(seats) == 0 {
		return false, nil
	}
	return true, nil

}
func (s *SeatsService) FindAllByShow(showId shows.ShowID) ([]Seat, error) {
	return s.r.FindAllByShow(showId)
}
func (s *SeatsService) FindById(seatId SeatId) (*Seat, error) {
	return s.r.FindById(seatId)
}
func (s *SeatsService) InitializeSeats(showId shows.ShowID) error {
	show, err := s.showService.FindByID(showId)
	if err != nil {
		return err
	}
	//if show.Status ==  {}
	exists, err := s.SeatsExistForShow(showId)
	if err != nil {
		return err
	}
	if exists {
		return ErrSeatsAlreadyExist
	}
	screenLayout, ok := s.screensConfig.Layouts[show.Screen]
	if !ok {
		return ErrInvalidScreen
	}
	var AllSeats []Seat
	for i := 0; i < screenLayout.Rows; i++ {
		for j := 1; j <= screenLayout.SeatsPerRow; j++ {
			OneSeat := Seat{
				SeatId:   SeatId(uuid.NewString()),
				ShowId:   showId,
				Status:   StatusAvailable,
				Position: string(rune('A'+i)) + strconv.Itoa(j),
				LockedAt: time.Time{},
				BookedAt: time.Time{},
			}
			AllSeats = append(AllSeats, OneSeat)
		}
	}
	err = s.r.SaveSeatsBulk(AllSeats)
	if err != nil {
		return err
	}
	return nil
}
func (s *SeatsService) LockSeats(showID shows.ShowID, seatIDs []SeatId) error {

	//  Validate input
	if len(seatIDs) == 0 {
		return ErrNoSeatsProvided
	}
	//  Validate show & lifecycle
	show, err := s.showService.FindByID(showID)
	if err != nil {
		return err
	}
	if show.Status != shows.SCHEDULED {
		return ErrInvalidShowStatus
	}

	//  define TTL
	var ttl = s.lockTTL

	//  Deduplicate seat IDs
	unique := make(map[SeatId]struct{})
	for _, id := range seatIDs {
		unique[id] = struct{}{}
	}
	deduped := make([]SeatId, 0, len(unique))
	for id := range unique {
		deduped = append(deduped, id)
	}

	//  Delegate atomic locking to repository
	now := time.Now()

	lockedCount, err := s.r.LockSeats(showID, deduped, now, ttl)
	if err != nil {
		return err
	}

	//  Enforce atomicity at the service boundary
	if lockedCount != len(deduped) {
		return ErrSeatsNotAvailable
	}
	return nil
}
func (s *SeatsService) UnLockSeats(showID shows.ShowID, seatIDs []SeatId) error {
	if len(seatIDs) == 0 {
		return ErrNoSeatsProvided
	}
	unique := make(map[SeatId]struct{})
	for _, id := range seatIDs {
		unique[id] = struct{}{}
	}
	deduped := make([]SeatId, 0, len(unique))
	for id := range unique {
		deduped = append(deduped, id)
	}
	err := s.r.UnlockSeats(showID, deduped)
	if err != nil {
		return err
	}
	return nil

}
func (s *SeatsService) ConfirmSeats(showID shows.ShowID, seatIDs []SeatId) error {
	if len(seatIDs) == 0 {
		return ErrNoSeatsProvided
	}
	show, err := s.showService.FindByID(showID)
	if err != nil {
		return err
	}
	if show.Status != shows.SCHEDULED {
		return ErrInvalidShowStatus
	}
	unique := make(map[SeatId]struct{})
	for _, id := range seatIDs {
		unique[id] = struct{}{}
	}
	deduped := make([]SeatId, 0, len(unique))
	for id := range unique {
		deduped = append(deduped, id)
	}

	now := time.Now()
	//  define TTL
	var ttl = s.lockTTL

	confirmedCount, err := s.r.ConfirmSeats(showID, deduped, now, ttl)
	if err != nil {
		return err
	}

	//  Enforce atomicity at the service boundary
	if confirmedCount != len(deduped) {
		return ErrSeatsNotAvailable
	}
	return nil

}
