package models

type Role struct {
	Id          uint64
	Name        string
	Description string
}

// Interface which implements reading roles
type RoleStorer interface {
	GetRoleAll() (*[]Role, error)
	GetRoleById(uint64) (*Role, error)
}
