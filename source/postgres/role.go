package postgres

import (
	"context"
	"errors"
	"kukus888/squadron/v2/models"

	"github.com/jackc/pgx/v5"
)

// Retrieves all roles from the database
func (pgad *PostgresAdapter) GetRoleAll() (*[]models.Role, error) {
	rows, err := pgad.pool.Query(context.Background(), `
		SELECT id, name, description FROM role
	`)
	if errors.Is(err, pgx.ErrNoRows) {
		return &[]models.Role{}, nil
	} else if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var r models.Role
		err := rows.Scan(&r.Id, &r.Name, &r.Description)
		if err != nil {
			return nil, err
		}
		roles = append(roles, r)
	}
	return &roles, nil
}

// Retrieves a role from the database by its id
func (pgad *PostgresAdapter) GetRoleById(id uint64) (*models.Role, error) {
	var r models.Role
	err := pgad.pool.QueryRow(context.Background(), `
		SELECT id, name, description FROM role WHERE id = $1
	`, id).Scan(&r.Id, &r.Name, &r.Description)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &r, nil
}
