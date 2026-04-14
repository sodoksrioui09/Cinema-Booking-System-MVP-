package movies

// Repository defines the persistence contract for Movies.
// It speaks ONLY in domain language.
type Repository interface {
	Save(movie Movie) error
	FindByID(id MovieID) (*Movie, error)
	FindAll(status *Status) ([]Movie, error)
	Update(movie Movie) error
}
