// Package migrations embeds the catalog SQL migrations.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
