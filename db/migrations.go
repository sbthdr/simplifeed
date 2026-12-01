// Package db holds the sql migrations
package db

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS
