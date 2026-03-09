package postgres

import (
	"context"
	"errors"
	"kukus888/squadron/v2/models"

	"github.com/jackc/pgx/v5"
)

// Base SELECT for song rows. Source columns use LEFT JOIN so they may be NULL.
// Creator/updater users and their roles are always present (NOT NULL FK).
const songSelectQuery = `
SELECT sg.id, sg.name, sg.author, sg.description,
       so.id, so.name, so.typ, so.description,
       sg.created_at,
       cu.id, cu.username, cu.password, cu.color, cu.enabled, cr.id, cr.name,
       sg.updated_at,
       uu.id, uu.username, uu.password, uu.color, uu.enabled, ur.id, ur.name
FROM song sg
LEFT JOIN source so ON sg.source_id = so.id
JOIN "user" cu ON sg.created_by = cu.id
JOIN role   cr ON cu.role_id    = cr.id
JOIN "user" uu ON sg.updated_by = uu.id
JOIN role   ur ON uu.role_id    = ur.id
`

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func scanSong(scan func(...any) error) (models.Song, error) {
	var sg models.Song
	sg.CreatedBy = &models.User{}
	sg.UpdatedBy = &models.User{}

	// source columns are nullable due to LEFT JOIN
	var sourceId *uint64
	var sourceName, sourceTyp, sourceDesc *string

	err := scan(
		&sg.Id, &sg.Name, &sg.Author, &sg.Description,
		&sourceId, &sourceName, &sourceTyp, &sourceDesc,
		&sg.CreatedAt,
		&sg.CreatedBy.Id, &sg.CreatedBy.Username, &sg.CreatedBy.Password, &sg.CreatedBy.Color, &sg.CreatedBy.Enabled, &sg.CreatedBy.Role.Id, &sg.CreatedBy.Role.Name,
		&sg.UpdatedAt,
		&sg.UpdatedBy.Id, &sg.UpdatedBy.Username, &sg.UpdatedBy.Password, &sg.UpdatedBy.Color, &sg.UpdatedBy.Enabled, &sg.UpdatedBy.Role.Id, &sg.UpdatedBy.Role.Name,
	)
	if err != nil {
		return sg, err
	}
	if sourceId != nil {
		sg.Source = &models.Source{
			Id:          *sourceId,
			Name:        derefStr(sourceName),
			Typ:         derefStr(sourceTyp),
			Description: derefStr(sourceDesc),
		}
	}
	return sg, nil
}

// Creates a new song in the database, returning its id
func (pgad *PostgresAdapter) CreateSong(sg models.Song) (uint64, error) {
	tx, err := pgad.pool.BeginTx(context.Background(), pgx.TxOptions{})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(context.Background())

	var sourceId *uint64
	if sg.Source != nil {
		sourceId = &sg.Source.Id
	}

	var id uint64
	err = tx.QueryRow(context.Background(), `
		INSERT INTO song (name, author, description, source_id, created_at, created_by, updated_at, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id
	`, sg.Name, sg.Author, sg.Description, sourceId, sg.CreatedAt, sg.CreatedBy.Id, sg.UpdatedAt, sg.UpdatedBy.Id).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit(context.Background())
}

// Retrieves a song from the database by its id
func (pgad *PostgresAdapter) GetSongById(id uint64) (*models.Song, error) {
	sg, err := scanSong(pgad.pool.QueryRow(context.Background(), songSelectQuery+`WHERE sg.id = $1`, id).Scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &sg, nil
}

// Retrieves all songs from the database
func (pgad *PostgresAdapter) GetSongAll() (*[]models.Song, error) {
	rows, err := pgad.pool.Query(context.Background(), songSelectQuery)
	if errors.Is(err, pgx.ErrNoRows) {
		return &[]models.Song{}, nil
	} else if err != nil {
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

// Updates a song record
func (pgad *PostgresAdapter) UpdateSong(sg models.Song) error {
	var sourceId *uint64
	if sg.Source != nil {
		sourceId = &sg.Source.Id
	}
	_, err := pgad.pool.Exec(context.Background(), `
		UPDATE song
		SET name = $1, author = $2, description = $3, source_id = $4, updated_at = $5, updated_by = $6
		WHERE id = $7
	`, sg.Name, sg.Author, sg.Description, sourceId, sg.UpdatedAt, sg.UpdatedBy.Id, sg.Id)
	return err
}

// Deletes a song record
func (pgad *PostgresAdapter) DeleteSong(sg models.Song) error {
	_, err := pgad.pool.Exec(context.Background(), `
		DELETE FROM song WHERE id = $1
	`, sg.Id)
	return err
}
