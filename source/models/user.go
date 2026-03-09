package models

type User struct {
	Id       uint64
	Username string
	Password string
	Color    string
	Enabled  bool
	Role     Role
}

// Interface which implements database access to User object
type UserStorer interface {
	// Creates a new user in the database. Returns the new user id
	CreateUser(User) (*uint64, error)
	// Retrieves the user from the database by its id
	GetUserById(uint64) (*User, error)
	// Retrieves the all users
	GetUserAll() (*[]User, error)
	// Checks if the user with the specified id has the specified role by role name
	HasRoleByName(uint64, string) (bool, error)
	// Update user
	UpdateUser(User) error
	// Delete (disable) user
	Disable(User) error
}
