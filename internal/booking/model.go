package booking

import (
	"cinema-booking-system/internal/seats"
	"cinema-booking-system/internal/shows"
	"time"
)

type BookingId string
type UserId string
type BookingStatus string

const (
	BookingPending   BookingStatus = "PENDING"   // seats locked, payment pending
	BookingConfirmed BookingStatus = "CONFIRMED" // seats booked
	BookingFailed    BookingStatus = "FAILED"    // payment failed
	BookingExpired   BookingStatus = "EXPIRED"   // TTL expired before confirm
	BookingCancelled BookingStatus = "CANCELLED" // user cancelled

)

type PaymentStatus string

const (
	PaymentPending PaymentStatus = "PENDING"
	PaymentSuccess PaymentStatus = "SUCCESS"
	PaymentFailed  PaymentStatus = "FAILED"
)

type Booking struct {
	Id      BookingId      `json:"id"`
	UserId  UserId         `json:"user_id"`
	ShowId  shows.ShowID   `json:"show_id"`
	SeatIds []seats.SeatId `json:"seat_ids"`

	Status        BookingStatus `json:"status"`
	PaymentStatus PaymentStatus `json:"payment_status"`

	CreatedAt time.Time `json:"created_at"`
	BookedAt  time.Time `json:"booked_at"`
	FailedAt  time.Time `json:"failed_at"`
}
