package postgres

import (
	"context"
	"errors"
	"kukus888/squadron/v2/models"

	"github.com/jackc/pgx/v5"
)

// Base SELECT for source rows, joining creator and updater users with their roles.
const sourceSelectQuery = `
SELECT s.id, s.name, s.typ, s.description, s.created_at,
       cu.id, cu.username, cu.password, cu.color, cu.enabled, cr.id, cr.name,
       s.updated_at,
       uu.id, uu.username, uu.password, uu.color, uu.enabled, ur.id, ur.name
FROM source s
JOIN "user" cu ON s.created_by = cu.id
JOIN role   cr ON cu.role_id   = cr.id
JOIN "user" uu ON s.updated_by = uu.id
JOIN role   ur ON uu.role_id   = ur.id
`

func scanSource(scan func(...any) error) (models.Source, error) {
	var s models.Source
	s.CreatedBy = &models.User{}
	s.UpdatedBy = &models.User{}
	err := scan(
		&s.Id, &s.Name, &s.Typ, &s.Description, &s.CreatedAt,
		&s.CreatedBy.Id, &s.CreatedBy.Username, &s.CreatedBy.Password, &s.CreatedBy.Color, &s.CreatedBy.Enabled, &s.CreatedBy.Role.Id, &s.CreatedBy.Role.Name,
		&s.UpdatedAt,
		&s.UpdatedBy.Id, &s.UpdatedBy.Username, &s.UpdatedBy.Password, &s.UpdatedBy.Color, &s.UpdatedBy.Enabled, &s.UpdatedBy.Role.Id, &s.UpdatedBy.Role.Name,
	)
	return s, err
}

// Creates a new source in the database, returning its id
func (pgad *PostgresAdapter) CreateSource(s models.Source) (uint64, error) {
	tx, err := pgad.pool.BeginTx(context.Background(), pgx.TxOptions{})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(context.Background())

	var id uint64
	err = tx.QueryRow(context.Background(), `
		INSERT INTO source (name, typ, description, created_at, created_by, updated_at, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id
	`, s.Name, s.Typ, s.Description, s.CreatedAt, s.CreatedBy.Id, s.UpdatedAt, s.UpdatedBy.Id).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit(context.Background())
}

// Retrieves a source from the database by its id
func (pgad *PostgresAdapter) GetSourceById(id uint64) (*models.Source, error) {
	s, err := scanSource(pgad.pool.QueryRow(context.Background(), sourceSelectQuery+`WHERE s.id = $1`, id).Scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &s, nil
}

// Retrieves all sources from the database
func (pgad *PostgresAdapter) GetSourceAll() (*[]models.Source, error) {
	rows, err := pgad.pool.Query(context.Background(), sourceSelectQuery)
	if errors.Is(err, pgx.ErrNoRows) {
		return &[]models.Source{}, nil
	} else if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sources []models.Source
	for rows.Next() {
		s, err := scanSource(rows.Scan)
		if err != nil {
			return nil, err
		}
		sources = append(sources, s)
	}
	return &sources, nil
}

// Updates a source record
func (pgad *PostgresAdapter) UpdateSource(s models.Source) error {
	_, err := pgad.pool.Exec(context.Background(), `
		UPDATE source
		SET name = $1, typ = $2, description = $3, updated_at = $4, updated_by = $5
		WHERE id = $6
	`, s.Name, s.Typ, s.Description, s.UpdatedAt, s.UpdatedBy.Id, s.Id)
	return err
}

// Deletes a source record
func (pgad *PostgresAdapter) DeleteSource(s models.Source) error {
	_, err := pgad.pool.Exec(context.Background(), `
		DELETE FROM source WHERE id = $1
	`, s.Id)
	return err
}
