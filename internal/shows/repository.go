package shows

type repository interface {
	FindAllByStatus(status *Status) ([]Show, error)
	FindAllByScreen(screen *Screen) ([]Show, error)
	Save(show Show) error
	FindByID(id ShowID) (*Show, error)
	FindAll() ([]Show, error)
	Update(show Show) error
}
