package seats

import (
	"cinema-booking-system/internal/shows"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
)

type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository creates a new PostgreSQL-backed repository.
func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

var ErrNotAllSeatsAvailable = errors.New("not all seats available")
var ErrNotAllSeatsLocked = errors.New("not all seats locked")
var ErrSeatNotFound = errors.New("seat not found")

func (r *PostgresRepository) LockSeats(showID shows.ShowID, deduped []SeatId, now time.Time, ttl time.Duration) (int, error) {

	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}

	// Safety: rollback unless we explicitly commit
	defer func() {
		_ = tx.Rollback() // always safe
	}()

	query := `
        UPDATE Seat
        SET
            status    = $1,
            locked_at = $2
        WHERE
            show_id = $3
            AND seat_id = ANY($4)
            AND (
                status = $5
                OR (
                    status = $6
                    AND locked_at + ($7 * INTERVAL '1 second') <= $2
                )
            )
    `

	result, err := tx.Exec(
		query,
		StatusLocked,       // $1
		now,                // $2
		showID,             // $3
		pq.Array(deduped),  // $4
		StatusAvailable,    // $5
		StatusLocked,       // $6
		int(ttl.Seconds()), // $7
	)
	if err != nil {
		return 0, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	//  Enforce ALL‑OR‑NOTHING
	if affected != int64(len(deduped)) {
		return int(affected), ErrNotAllSeatsAvailable
	}

	// Success: persist changes
	if err = tx.Commit(); err != nil {
		return 0, err
	}

	return int(affected), nil
}
func (r *PostgresRepository) UnlockSeats(showID shows.ShowID, deduped []SeatId) error {
	query := `
		UPDATE Seat
			SET status = $1,
				locked_at = $2
			WHERE
			    show_id = $3
			AND seat_id = ANY($4)
			AND status = $5
`
	_, err := r.db.Exec(
		query,
		StatusAvailable,
		nil,
		showID,
		pq.Array(deduped),
		StatusLocked)
	if err != nil {
		return err
	}
	return nil

}
func (r *PostgresRepository) ConfirmSeats(showID shows.ShowID, deduped []SeatId, now time.Time, ttl time.Duration) (int, error) {

	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}

	// Safety: rollback unless we explicitly commit
	defer func() {
		_ = tx.Rollback() // always safe
	}()

	query := `
		UPDATE Seat	
			SET status = $1,
			    locked_at = $2,
				booked_at = $3
		WHERE 
		    show_id = $4
		AND seat_id = ANY($5)
		AND status = $6
		AND locked_at + $7 > $8

`
	result, err := tx.Exec(
		query,
		StatusBooked,      // $1
		nil,               // $2
		now,               // $3
		showID,            // $4
		pq.Array(deduped), // $5
		StatusLocked,      // $6
		ttl,               //$7
		now,               // $8
	)

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	//  Enforce ALL‑OR‑NOTHING
	if affected != int64(len(deduped)) {
		return int(affected), ErrNotAllSeatsLocked
	}

	// Success: persist changes
	if err = tx.Commit(); err != nil {
		return 0, err
	}

	return int(affected), nil
}
func (r *PostgresRepository) SaveSeatsBulk(seats []Seat) error {

	if len(seats) == 0 {
		return nil
	}

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	// Safety net: rollback unless we commit
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var (
		valueStrings []string
		valueArgs    []any
	)
	for i, seat := range seats {

		offset := i * 6

		valueStrings = append(valueStrings, fmt.Sprintf("($%d,$%d,$%d,$%d,$%d,$%d)", offset+1, offset+2, offset+3, offset+4, offset+5, offset+6))
		valueArgs = append(valueArgs, seat.SeatId, seat.ShowId, seat.Status, seat.Position, seat.LockedAt, seat.BookedAt)
	}

	query := fmt.Sprintf(`
        INSERT INTO seats (
            seat_id,
            show_id,
            status,
            position,
            locked_at,
            booked_at
        ) VALUES %s
    `, strings.Join(valueStrings, ","))

	if _, err = tx.Exec(query, valueArgs...); err != nil {
		return err
	}

	err = tx.Commit()

	return err

}
func (r *PostgresRepository) FindAllByShow(showId shows.ShowID) ([]Seat, error) {
	query := `
		SELECT seat_id,
				show_id,
				status,
				position,
				locked_at,
				booked_at
				FROM Seat
					WHERE show_id = $1
`
	rows, err := r.db.Query(query, showId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var seats []Seat
	for rows.Next() {
		var seat Seat
		if err := rows.Scan(
			&seat.SeatId,
			&seat.ShowId,
			&seat.Status,
			&seat.Position,
			&seat.LockedAt,
			&seat.BookedAt,
		); err != nil {
			return nil, err
		}
		seats = append(seats, seat)
	}
	return seats, nil
}
func (r *PostgresRepository) FindById(seatId SeatId) (*Seat, error) {
	query := `
		SELECT seat_id,
				show_id,
				status,
				position,
				locked_at,
				booked_at
				FROM Seat
					WHERE seat_id = $1
		`
	row := r.db.QueryRow(query, seatId)
	var seat Seat
	if err := row.Scan(
		&seat.SeatId,
		&seat.ShowId,
		&seat.Status,
		&seat.Position,
		&seat.LockedAt,
		&seat.BookedAt,
	); err != nil {
		return nil, ErrSeatNotFound
	}
	return &seat, nil
}
