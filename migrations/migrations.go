// Package migrations embeds the SQL migration files.
package migrations

import "embed"

// Files holds the embedded *.sql migrations.
//
//go:embed *.sql
var Files embed.FS
