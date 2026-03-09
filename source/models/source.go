package models

import "time"

type Source struct {
	Id          uint64
	Name        string
	Typ         string
	Description string
	CreatedAt   time.Time
	CreatedBy   *User
	UpdatedAt   time.Time
	UpdatedBy   *User
}

// Interface which implements database access to Source object
type SourceStorer interface {
	// Creates a new Source in DB, returning id
	CreateSource(Source) (uint64, error)
	// Gets Source by its id
	GetSourceById(uint64) (*Source, error)
	// Gets all Sources from DB
	GetSourceAll() (*[]Source, error)
	// Updates the record
	UpdateSource(Source) error
	// Deletes the Source
	DeleteSource(Source) error
}
