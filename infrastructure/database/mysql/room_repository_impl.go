package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"rt/domain/model"
)

type RoomRepositoryImpl struct {
	db *sql.DB
}

func NewRoomRepository(db *sql.DB) *RoomRepositoryImpl {
	return &RoomRepositoryImpl{db: db}
}

func (r *RoomRepositoryImpl) Create(ctx context.Context, room *model.Room) error {
	query := `
        INSERT INTO rooms (id, movie, poster_url, time, price, created_at)
        VALUES (?, ?, ?, ?, ?, ?)
    `

	_, err := r.db.ExecContext(ctx, query,
		room.ID,
		room.Movie,
		room.PosterURL,
		room.Time,
		room.Price,
		room.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("error creating room: %w", err)
	}

	return nil
}

func (r *RoomRepositoryImpl) FindByID(ctx context.Context, id string) (*model.Room, error) {
	query := `
        SELECT id, movie, poster_url, time, price, created_at
        FROM rooms
        WHERE id = ?
    `

	var room model.Room
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&room.ID,
		&room.Movie,
		&room.PosterURL,
		&room.Time,
		&room.Price,
		&room.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &room, nil
}

func (r *RoomRepositoryImpl) FindAll(ctx context.Context) ([]*model.Room, error) {
	query := `
        SELECT id, movie, poster_url, time, price, created_at
        FROM rooms
        ORDER BY created_at DESC
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []*model.Room
	for rows.Next() {
		var room model.Room
		err := rows.Scan(
			&room.ID,
			&room.Movie,
			&room.PosterURL,
			&room.Time,
			&room.Price,
			&room.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, &room)
	}

	return rooms, nil
}

func (r *RoomRepositoryImpl) Update(ctx context.Context, room *model.Room) error {
	query := `
        UPDATE rooms
        SET movie = ?, poster_url = ?, time = ?, price = ?
        WHERE id = ?
    `

	result, err := r.db.ExecContext(ctx, query,
		room.Movie,
		room.PosterURL,
		room.Time,
		room.Price,
		room.ID,
	)
	if err != nil {
		return fmt.Errorf("error updating room: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("room not found")
	}

	return nil
}

func (r *RoomRepositoryImpl) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM rooms WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("error deleting room: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("room not found")
	}

	return nil
}
