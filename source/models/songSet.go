package models

import "time"

type SongSet struct {
	Id        uint64
	Name      string
	Songs     *[]Song
	CreatedAt time.Time
	CreatedBy *User
	UpdatedAt time.Time
	UpdatedBy *User
}

// Interface which implements database access to SongSet object
type SongSetStorer interface {
	// Creates a new SongSet in DB, returning id
	CreateSongSet(SongSet) (uint64, error)
	// Gets SongSet by its id
	GetSongSetById(uint64) (*SongSet, error)
	// Gets all SongSets from DB
	GetSongSetAll() (*[]SongSet, error)
	// Updates the record
	UpdateSongSet(SongSet) error
	// Deletes the SongSet
	DeleteSongSet(SongSet) error
}
