// Package migrations embeds SQL schema migration files into the compiled binary.
package migrations

import "embed"

// FS exposes embedded SQL migration files to the database migrator at startup.
//
//go:embed *.sql
var FS embed.FS
