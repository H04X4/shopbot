// Package migrations embeds the order SQL migrations.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
