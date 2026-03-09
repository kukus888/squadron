package postgres

import (
	"context"
	"errors"
	"kukus888/squadron/v2/models"

	"github.com/jackc/pgx/v5"
)

// Creates a new user in the database. Returns the new user id
func (pgad *PostgresAdapter) CreateUser(u models.User) (*uint64, error) {
	tx, err := pgad.pool.BeginTx(context.Background(), pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())

	// Insert the user
	var id uint64
	err = tx.QueryRow(context.Background(), `
		INSERT INTO "user" (
			username, password, color, enabled, role_id
		) VALUES ($1, $2, $3, $4, $5) RETURNING id
	`, u.Username, u.Password, u.Color, u.Enabled, u.Role.Id).Scan(&id)
	if err != nil {
		return nil, err
	}
	return &id, tx.Commit(context.Background())
}

// Retrieves the user from the database by its id
func (pgad *PostgresAdapter) GetUserById(id uint64) (*models.User, error) {
	var u models.User
	err := pgad.pool.QueryRow(context.Background(), `
		SELECT u.id, u.username, u.password, u.color, u.enabled, r.id, r.name
		FROM "user" u
		JOIN role r ON u.role_id = r.id
		WHERE u.id = $1
	`, id).Scan(&u.Id, &u.Username, &u.Password, &u.Color, &u.Enabled, &u.Role.Id, &u.Role.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &u, nil
}

// Retrieves the all users
func (pgad *PostgresAdapter) GetUserAll() (*[]models.User, error) {
	rows, err := pgad.pool.Query(context.Background(), `
		SELECT u.id, u.username, u.password, u.color, u.enabled, r.id, r.name
		FROM "user" u
		JOIN role r ON u.role_id = r.id
	`)
	if errors.Is(err, pgx.ErrNoRows) {
		return &[]models.User{}, nil
	} else if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.Id, &u.Username, &u.Password, &u.Color, &u.Enabled, &u.Role.Id, &u.Role.Name)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return &users, nil
}

// Checks if the user has the specified role by role name
func (pgad *PostgresAdapter) HasRoleByName(userId uint64, roleName string) (bool, error) {
	var exists bool
	err := pgad.pool.QueryRow(context.Background(), `
		SELECT EXISTS (
			SELECT 1
			FROM "user" u
			JOIN role r ON u.role_id = r.id
			WHERE u.id = $1 AND r.name = $2
		)
	`, userId, roleName).Scan(&exists)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return exists, err
}

// Update user
func (pgad *PostgresAdapter) UpdateUser(u models.User) error {
	_, err := pgad.pool.Exec(context.Background(), `
		UPDATE "user"
		SET username = $1, password = $2, color = $3, enabled = $4, role_id = $5
		WHERE id = $6
	`, u.Username, u.Password, u.Color, u.Enabled, u.Role.Id, u.Id)
	return err
}

// Delete (disable) user
func (pgad *PostgresAdapter) Disable(u models.User) error {
	_, err := pgad.pool.Exec(context.Background(), `
		UPDATE "user"
		SET enabled = false
		WHERE id = $1
	`, u.Id)
	return err
}
