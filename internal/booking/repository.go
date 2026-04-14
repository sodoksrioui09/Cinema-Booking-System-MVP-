package booking

type repository interface {
	RegisterBooking(booking *Booking) (*Booking, error)
	UpdateBooking(booking *Booking) (*Booking, error)
	FindBookingById(id BookingId) (*Booking, error)
}
