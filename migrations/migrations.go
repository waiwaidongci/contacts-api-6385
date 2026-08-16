// Package migrations embeds the SQL migration files so repository code can
// apply them without depending on the process working directory.
package migrations

import (
	"embed"
)

// FS contains the SQL migration files, ordered by filename.
//
//go:embed *.sql
var FS embed.FS
