package shows

import (
	"database/sql"
	"errors"
)

type PostgresRepo struct {
	db *sql.DB
}

var ErrShowNotFound = errors.New("show not found")
var ErrInvalidScreen = errors.New("invalid screen")

func NewPostgresRepo(db *sql.DB) *PostgresRepo {
	return &PostgresRepo{db: db}
}
func (r *PostgresRepo) Save(show Show) error {
	query := `
			INSERT INTO Show (
			    id,movie_id,Screen,duration,status,scheduled_start_time, scheduled_end_time,created_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
`
	_, err := r.db.Exec(
		query,
		show.Id,
		show.MovieId,
		show.Screen,
		show.Duration,
		show.Status,
		show.ScheduledStartTime,
		show.ScheduledEndTime,
		show.CreatedAt,
	)
	return err
}
func (r *PostgresRepo) Update(show Show) error {
	query := `
		UPDATE Show
			SET
			    screen = $1,
			    duration = $2,
			    status = $3,
			    scheduled_start_time = $4,
			    scheduled_end_time = $5
		WHERE id = $6
`
	result, err := r.db.Exec(
		query,
		show.Screen,
		show.Duration,
		show.Status,
		show.ScheduledStartTime,
		show.ScheduledEndTime,
		show.Id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrShowNotFound
	}
	return nil
}
func (r *PostgresRepo) FindById(id ShowID) (*Show, error) {
	query := `
		SELECT  id,movie_id,Screen,duration,status,scheduled_start_time, scheduled_end_time,created_at
		FROM Show
		WHERE id = $1
`
	row := r.db.QueryRow(query, id)
	var show Show
	err := row.Scan(
		&show.Id,
		&show.MovieId,
		&show.Screen,
		&show.Duration,
		&show.Status,
		&show.ScheduledStartTime,
		&show.ScheduledEndTime,
		&show.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err != nil {
		return nil, ErrShowNotFound
	}
	return &show, err
}
func (r *PostgresRepo) FindAll() ([]Show, error) {
	query := `
		SELECT id,movie_id,Screen,duration,status,scheduled_start_time, scheduled_end_time,created_at
		FROM shows
`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var shows []Show
	for rows.Next() {
		var show Show
		if err := rows.Scan(
			&show.Id,
			&show.MovieId,
			&show.Screen,
			&show.Duration,
			&show.Status,
			&show.ScheduledStartTime,
			&show.ScheduledEndTime,
			&show.CreatedAt,
		); err != nil {
			return nil, err
		}
		shows = append(shows, show)
	}
	return shows, nil

}
func (r *PostgresRepo) FindByStatus(status *Status) ([]Show, error) {
	query := `
		SELECT  id,movie_id,Screen,duration,status,scheduled_start_time, scheduled_end_time,created_at
		FROM shows
	
`
	var rows *sql.Rows
	var err error
	if status != nil {
		rows, err = r.db.Query(query+" WHERE status = $1", *status)
	} else {
		return nil, ErrInvalidStatus
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var shows []Show
	for rows.Next() {
		var show Show
		if err := rows.Scan(
			&show.Id,
			&show.MovieId,
			&show.Screen,
			&show.Duration,
			&show.Status,
			&show.ScheduledStartTime,
			&show.ScheduledEndTime,
			&show.CreatedAt,
		); err != nil {
			return nil, err
		}
		shows = append(shows, show)
	}
	return shows, err
}
func (r *PostgresRepo) FindAllByScreen(screen *Screen) ([]Show, error) {
	query := `
		SELECT  id,movie_id,Screen,duration,status,scheduled_start_time, scheduled_end_time,created_at
		FROM shows
	
`
	var rows *sql.Rows
	var err error
	if screen != nil {
		rows, err = r.db.Query(query+" WHERE screen = $1", *screen)
	} else {
		return nil, ErrInvalidScreen
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var shows []Show
	for rows.Next() {
		var show Show
		if err := rows.Scan(
			&show.Id,
			&show.MovieId,
			&show.Screen,
			&show.Duration,
			&show.Status,
			&show.ScheduledStartTime,
			&show.ScheduledEndTime,
			&show.CreatedAt,
		); err != nil {
			return nil, err
		}
		shows = append(shows, show)
	}
	return shows, err
}
