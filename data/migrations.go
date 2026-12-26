package data

import (
	"embed"
	"io/fs"
)

// Migrations contains the versioned SQL files applied by the backend at startup.
// The files remain available in the repository for inspection and local tooling.
//
//go:embed migrations/*.sql
var Migrations embed.FS

func MigrationFiles() (fs.FS, error) {
	return fs.Sub(Migrations, "migrations")
}
