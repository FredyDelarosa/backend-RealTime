package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"rt/domain/model"
	"rt/domain/port"
	"strings"
)

type SeatRepositoryImpl struct {
	db *sql.DB
}

func NewSeatRepository(db *sql.DB) port.SeatRepository {
	return &SeatRepositoryImpl{db: db}
}

func (r *SeatRepositoryImpl) FindByRoom(ctx context.Context, roomID string) ([]*model.Seat, error) {
	query := `
        SELECT id, room_id, row_char, seat_number, status, user_id, version
        FROM seats
        WHERE room_id = ?
        ORDER BY row_char, seat_number
    `

	rows, err := r.db.QueryContext(ctx, query, roomID)
	if err != nil {
		return nil, fmt.Errorf("error querying seats: %w", err)
	}
	defer rows.Close()

	var seats []*model.Seat
	for rows.Next() {
		var seat model.Seat
		var status string
		err := rows.Scan(
			&seat.ID,
			&seat.RoomID,
			&seat.Row,
			&seat.Number,
			&status,
			&seat.UserID,
			&seat.Version,
		)
		if err != nil {
			return nil, err
		}

		seat.Status = model.SeatStatus(status)
		seats = append(seats, &seat)
	}

	return seats, nil
}

func (r *SeatRepositoryImpl) UpdateWithVersion(ctx context.Context, seat *model.Seat) error {

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var currentVersion int
	var currentStatus string
	var currentUserID sql.NullString

	checkQuery := `
        SELECT version, status, user_id 
        FROM seats 
        WHERE id = ? FOR UPDATE
    `

	err = tx.QueryRowContext(ctx, checkQuery, seat.ID).Scan(
		&currentVersion,
		&currentStatus,
		&currentUserID,
	)
	if err != nil {
		return fmt.Errorf("error checking seat version: %w", err)
	}

	if currentVersion != seat.Version-1 {
		return fmt.Errorf("optimistic lock failed: version mismatch (expected: %d, got: %d)",
			seat.Version-1, currentVersion)
	}

	updateQuery := `
        UPDATE seats 
        SET status = ?, user_id = ?, version = version + 1
        WHERE id = ? AND version = ?
    `

	result, err := tx.ExecContext(ctx, updateQuery,
		string(seat.Status),
		seat.UserID,
		seat.ID,
		currentVersion,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("optimistic lock failed: no rows updated")
	}

	var newVersion int
	err = tx.QueryRowContext(ctx, "SELECT version FROM seats WHERE id = ?", seat.ID).Scan(&newVersion)
	if err != nil {
		return err
	}

	seat.Version = newVersion

	return tx.Commit()
}

func (r *SeatRepositoryImpl) BatchUpdate(ctx context.Context, seats []*model.Seat) error {
	if len(seats) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	values := make([]string, 0, len(seats))
	args := make([]interface{}, 0)

	for _, seat := range seats {
		values = append(values, fmt.Sprintf("(?, ?, ?, ?, ?, ?, ?)"))
		args = append(args,
			seat.ID,
			seat.RoomID,
			seat.Row,
			seat.Number,
			string(seat.Status),
			seat.UserID,
			seat.Version,
		)
	}

	query := fmt.Sprintf(`
        INSERT INTO seats (id, room_id, row_char, seat_number, status, user_id, version)
        VALUES %s
    `, strings.Join(values, ","))

	_, err = tx.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *SeatRepositoryImpl) UpdateStatus(ctx context.Context, seatID string, status model.SeatStatus, userID string, version int) error {
	query := `
        UPDATE seats
        SET status = ?, user_id = ?, version = version + 1
        WHERE id = ? AND version = ?
    `

	result, err := r.db.ExecContext(ctx, query, string(status), userID, seatID, version)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no se pudo actualizar el asiento: version conflict o asiento no existe")
	}

	return nil
}

func (r *SeatRepositoryImpl) FindByID(ctx context.Context, seatID string) (*model.Seat, error) {
	query := `
        SELECT id, room_id, row_char, seat_number, status, user_id, version
        FROM seats
        WHERE id = ?
    `

	var seat model.Seat
	var status string
	var userID sql.NullString

	err := r.db.QueryRowContext(ctx, query, seatID).Scan(
		&seat.ID,
		&seat.RoomID,
		&seat.Row,
		&seat.Number,
		&status,
		&userID,
		&seat.Version,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	seat.Status = model.SeatStatus(status)
	if userID.Valid {
		seat.UserID = userID.String
	}

	return &seat, nil
}
