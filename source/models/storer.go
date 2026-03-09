package models

// Storer is an interface used to fulfill demands such as of a database
type Storer interface {
	RoleStorer
	UserStorer
	SourceStorer
	SongStorer
	SongSetStorer
}
