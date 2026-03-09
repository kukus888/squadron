package models

import "time"

type Song struct {
	Id          uint64
	Name        string
	Author      string
	Description string
	Source      *Source
	CreatedAt   time.Time
	CreatedBy   *User
	UpdatedAt   time.Time
	UpdatedBy   *User
}

// Interface which implements database access to Song object
type SongStorer interface {
	// Creates a new Song in DB, returning id
	CreateSong(Song) (uint64, error)
	// Gets Song by its id
	GetSongById(uint64) (*Song, error)
	// Gets all Songs from DB
	GetSongAll() (*[]Song, error)
	// Updates the record
	UpdateSong(Song) error
	// Deletes the Song
	DeleteSong(Song) error
}
