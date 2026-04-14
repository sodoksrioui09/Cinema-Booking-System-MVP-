package booking

import (
	"cinema-booking-system/internal/seats"
	"cinema-booking-system/internal/shows"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Bookingservice struct {
	r            repository
	seatsService seats.SeatsService
	db           *sql.DB
}

var ErrNotValidUserId = errors.New("not valid user id")
var ErrInPaymentProcess = errors.New("payment process error")
var ErrNotValidBookingId = errors.New("not valid booking id")
var ErrNotValidBookingLifeCycle = errors.New("not valid booking life cycle")

func NewService(r repository, seatsService seats.SeatsService, db *sql.DB) Bookingservice {
	return Bookingservice{
		r:            r,
		seatsService: seatsService,
		db:           db,
	}
}

func (s *Bookingservice) InitiatePayment() error {
	// call external payment gateway
	return nil
}

func (s *Bookingservice) ConfirmPayment() error {
	return s.InitiatePayment()
}

func (s *Bookingservice) StartBooking(userId UserId, show shows.ShowID, seatIDs []seats.SeatId) (*BookingId, error) {
	if userId == "" {
		return nil, ErrNotValidUserId
	}

	now := time.Now()

	bookingToCreate := &Booking{
		Id:      BookingId(uuid.NewString()),
		UserId:  userId,
		ShowId:  show,
		SeatIds: seatIDs,

		Status:        BookingPending,
		PaymentStatus: PaymentPending,

		CreatedAt: now,
		BookedAt:  time.Time{},
		FailedAt:  time.Time{},
	}

	booking, err := s.r.RegisterBooking(bookingToCreate)
	if err != nil {
		return nil, err
	}

	err = s.seatsService.LockSeats(show, seatIDs)
	if err != nil {
		booking.Status = BookingFailed
		booking.FailedAt = time.Now()
		booking.PaymentStatus = PaymentFailed

		_, updateErr := s.r.UpdateBooking(booking)
		if updateErr != nil {
			return nil, updateErr
		}

		return nil, err
	}

	err = s.InitiatePayment()
	if err != nil {
		unlockErr := s.seatsService.UnLockSeats(show, seatIDs)
		if unlockErr != nil {
			return nil, unlockErr
		}

		booking.Status = BookingFailed
		booking.FailedAt = time.Now()
		booking.PaymentStatus = PaymentFailed

		_, updateErr := s.r.UpdateBooking(booking)
		if updateErr != nil {
			return nil, updateErr
		}

		return nil, ErrInPaymentProcess
	}

	return &booking.Id, nil
}

func (s *Bookingservice) ConfirmBooking(bookingId BookingId) error {
	if bookingId == "" {
		return ErrNotValidBookingId
	}

	booking, err := s.r.FindBookingById(bookingId)
	if err != nil {
		return err
	}

	switch booking.Status {
	case BookingFailed, BookingCancelled, BookingExpired:
		return ErrNotValidBookingLifeCycle
	case BookingConfirmed:
		return nil
	case BookingPending:
		// continue
	}

	err = s.seatsService.ConfirmSeats(booking.ShowId, booking.SeatIds)
	if err != nil {
		booking.Status = BookingFailed
		booking.FailedAt = time.Now()
		booking.PaymentStatus = PaymentFailed

		_, updateErr := s.r.UpdateBooking(booking)
		if updateErr != nil {
			return updateErr
		}

		return err
	}

	err = s.ConfirmPayment()
	if err != nil {
		_ = s.seatsService.UnLockSeats(booking.ShowId, booking.SeatIds)

		booking.Status = BookingFailed
		booking.FailedAt = time.Now()
		booking.PaymentStatus = PaymentFailed

		_, updateErr := s.r.UpdateBooking(booking)
		if updateErr != nil {
			return updateErr
		}

		return ErrInPaymentProcess
	}

	booking.BookedAt = time.Now()
	booking.Status = BookingConfirmed
	booking.PaymentStatus = PaymentSuccess

	_, err = s.r.UpdateBooking(booking)
	if err != nil {
		return err
	}

	return nil
}

func (s Bookingservice) CancelBooking(bookingId BookingId) error {
	if bookingId == "" {
		return ErrNotValidBookingId
	}

	booking, err := s.r.FindBookingById(bookingId)
	if err != nil {
		return err
	}

	switch booking.Status {
	case BookingFailed, BookingConfirmed, BookingExpired:
		return ErrNotValidBookingLifeCycle
	case BookingCancelled:
		return nil
	case BookingPending:
		// continue
	}

	err = s.seatsService.UnLockSeats(booking.ShowId, booking.SeatIds)
	if err != nil {
		return err
	}

	booking.Status = BookingCancelled
	booking.FailedAt = time.Now()
	booking.PaymentStatus = PaymentFailed

	_, err = s.r.UpdateBooking(booking)
	if err != nil {
		return err
	}

	return nil
}
