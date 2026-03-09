package postgres

import (
	"context"
	"errors"
	"kukus888/squadron/v2/models"

	"github.com/jackc/pgx/v5"
)

// Base SELECT for song_set rows, joining creator and updater users with their roles.
const songSetSelectQuery = `
SELECT ss.id, ss.name, ss.created_at,
       cu.id, cu.username, cu.password, cu.color, cu.enabled, cr.id, cr.name,
       ss.updated_at,
       uu.id, uu.username, uu.password, uu.color, uu.enabled, ur.id, ur.name
FROM song_set ss
JOIN "user" cu ON ss.created_by = cu.id
JOIN role   cr ON cu.role_id    = cr.id
JOIN "user" uu ON ss.updated_by = uu.id
JOIN role   ur ON uu.role_id    = ur.id
`

func scanSongSet(scan func(...any) error) (models.SongSet, error) {
	var ss models.SongSet
	ss.CreatedBy = &models.User{}
	ss.UpdatedBy = &models.User{}
	err := scan(
		&ss.Id, &ss.Name, &ss.CreatedAt,
		&ss.CreatedBy.Id, &ss.CreatedBy.Username, &ss.CreatedBy.Password, &ss.CreatedBy.Color, &ss.CreatedBy.Enabled, &ss.CreatedBy.Role.Id, &ss.CreatedBy.Role.Name,
		&ss.UpdatedAt,
		&ss.UpdatedBy.Id, &ss.UpdatedBy.Username, &ss.UpdatedBy.Password, &ss.UpdatedBy.Color, &ss.UpdatedBy.Enabled, &ss.UpdatedBy.Role.Id, &ss.UpdatedBy.Role.Name,
	)
	return ss, err
}

// loadSongsForSet fetches the ordered list of songs belonging to a given set.
func (pgad *PostgresAdapter) loadSongsForSet(setId uint64) (*[]models.Song, error) {
	rows, err := pgad.pool.Query(context.Background(),
		songSelectQuery+`JOIN song_set_bindings ssb ON ssb.song_id = sg.id
		WHERE ssb.set_id = $1
		ORDER BY ssb.position`,
		setId,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var songs []models.Song
	for rows.Next() {
		sg, err := scanSong(rows.Scan)
		if err != nil {
			return nil, err
		}
		songs = append(songs, sg)
	}
	return &songs, nil
}

// Creates a new song set (and its song bindings) in the database, returning its id
func (pgad *PostgresAdapter) CreateSongSet(ss models.SongSet) (uint64, error) {
	tx, err := pgad.pool.BeginTx(context.Background(), pgx.TxOptions{})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(context.Background())

	var id uint64
	err = tx.QueryRow(context.Background(), `
		INSERT INTO song_set (name, created_at, created_by, updated_at, updated_by)
		VALUES ($1, $2, $3, $4, $5) RETURNING id
	`, ss.Name, ss.CreatedAt, ss.CreatedBy.Id, ss.UpdatedAt, ss.UpdatedBy.Id).Scan(&id)
	if err != nil {
		return 0, err
	}

	if ss.Songs != nil {
		for i, song := range *ss.Songs {
			_, err = tx.Exec(context.Background(), `
				INSERT INTO song_set_bindings (song_id, set_id, position) VALUES ($1, $2, $3)
			`, song.Id, id, i)
			if err != nil {
				return 0, err
			}
		}
	}

	return id, tx.Commit(context.Background())
}

// Retrieves a song set (including its ordered songs) from the database by its id
func (pgad *PostgresAdapter) GetSongSetById(id uint64) (*models.SongSet, error) {
	ss, err := scanSongSet(pgad.pool.QueryRow(context.Background(), songSetSelectQuery+`WHERE ss.id = $1`, id).Scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	songs, err := pgad.loadSongsForSet(ss.Id)
	if err != nil {
		return nil, err
	}
	ss.Songs = songs
	return &ss, nil
}

// Retrieves all song sets (including their ordered songs) from the database
func (pgad *PostgresAdapter) GetSongSetAll() (*[]models.SongSet, error) {
	rows, err := pgad.pool.Query(context.Background(), songSetSelectQuery)
	if errors.Is(err, pgx.ErrNoRows) {
		return &[]models.SongSet{}, nil
	} else if err != nil {
		return nil, err
	}

	// Collect sets first so the rows cursor is exhausted before issuing follow-up queries.
	var sets []models.SongSet
	for rows.Next() {
		ss, err := scanSongSet(rows.Scan)
		if err != nil {
			rows.Close()
			return nil, err
		}
		sets = append(sets, ss)
	}
	rows.Close()

	for i := range sets {
		songs, err := pgad.loadSongsForSet(sets[i].Id)
		if err != nil {
			return nil, err
		}
		sets[i].Songs = songs
	}
	return &sets, nil
}

// Updates a song set name and replaces its song bindings
func (pgad *PostgresAdapter) UpdateSongSet(ss models.SongSet) error {
	tx, err := pgad.pool.BeginTx(context.Background(), pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(context.Background(), `
		UPDATE song_set
		SET name = $1, updated_at = $2, updated_by = $3
		WHERE id = $4
	`, ss.Name, ss.UpdatedAt, ss.UpdatedBy.Id, ss.Id)
	if err != nil {
		return err
	}

	_, err = tx.Exec(context.Background(), `DELETE FROM song_set_bindings WHERE set_id = $1`, ss.Id)
	if err != nil {
		return err
	}

	if ss.Songs != nil {
		for i, song := range *ss.Songs {
			_, err = tx.Exec(context.Background(), `
				INSERT INTO song_set_bindings (song_id, set_id, position) VALUES ($1, $2, $3)
			`, song.Id, ss.Id, i)
			if err != nil {
				return err
			}
		}
	}

	return tx.Commit(context.Background())
}

// Deletes a song set and its bindings
func (pgad *PostgresAdapter) DeleteSongSet(ss models.SongSet) error {
	tx, err := pgad.pool.BeginTx(context.Background(), pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(context.Background(), `DELETE FROM song_set_bindings WHERE set_id = $1`, ss.Id)
	if err != nil {
		return err
	}
	_, err = tx.Exec(context.Background(), `DELETE FROM song_set WHERE id = $1`, ss.Id)
	if err != nil {
		return err
	}

	return tx.Commit(context.Background())
}
