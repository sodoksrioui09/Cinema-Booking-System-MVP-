package movies

import "database/sql"

// PostgresRepository is a concrete PostgreSQL implementation
// of the Movie repository.
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository creates a new PostgreSQL-backed repository.
func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Save(movie Movie) error {
	query := `
        INSERT INTO movies (
            id, title, duration, description, status, created_at, released_at
        ) VALUES ($1, $2, $3, $4, $5, $6, $7)
    `
	_, err := r.db.Exec(
		query,
		movie.ID,
		movie.Title,
		movie.Duration,
		movie.Description,
		movie.Status,
		movie.CreatedAt,
		movie.ReleasedAt,
	)
	return err
}
func (r *PostgresRepository) Update(movie Movie) error {
	query := `
        UPDATE Movie
        SET
            title        = $1,
            duration     = $2,
            description  = $3,
            status       = $4,
            created_at   = $5,
            released_at  = $6
        WHERE id = $7
    `

	result, err := r.db.Exec(
		query,
		movie.Title,
		movie.Duration,
		movie.Description,
		movie.Status,
		movie.CreatedAt,
		movie.ReleasedAt,
		movie.ID,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrMovieNotFound
	}
	return nil
}

func (r *PostgresRepository) FindByID(id MovieID) (*Movie, error) {
	query := `
        SELECT id, title, duration, description, status, created_at, released_at
        FROM Movie
        WHERE id = $1
    `

	row := r.db.QueryRow(query, id)

	var movie Movie
	err := row.Scan(
		&movie.ID,
		&movie.Title,
		&movie.Duration,
		&movie.Description,
		&movie.Status,
		&movie.CreatedAt,
		&movie.ReleasedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &movie, nil
}

func (r *PostgresRepository) FindAll(status *Status) ([]Movie, error) {
	baseQuery := `
        SELECT id, title, duration, description, status, created_at, released_at
        FROM Movie
    `
	var rows *sql.Rows
	var err error

	if status != nil {
		rows, err = r.db.Query(baseQuery+" WHERE status = $1", *status)
	} else {
		rows, err = r.db.Query(baseQuery)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var movies []Movie

	for rows.Next() {
		var m Movie
		if err := rows.Scan(
			&m.ID,
			&m.Title,
			&m.Duration,
			&m.Description,
			&m.Status,
			&m.CreatedAt,
			&m.ReleasedAt,
		); err != nil {
			return nil, err
		}
		movies = append(movies, m)
	}

	return movies, nil
}
