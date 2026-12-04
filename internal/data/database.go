package data

import (
	"fmt"

	"github.com/cockroachdb/pebble"
)

type Database struct {
	Database *pebble.DB
}

func NewDatabase(FileName string) (*Database, error) {
	db, err := pebble.Open(FileName, &pebble.Options{})
	if err != nil {
		return nil, fmt.Errorf("failed opening database: %v", err)
	}
	defer db.Close()

	return &Database{
		db,
	}, nil
}
