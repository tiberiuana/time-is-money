// Package migrations registers Pocketbase database migrations.
//
// Add new migration files to this package following the naming convention:
//
//	YYYYMMDD_HHMMSS_description.go
//
// Import this package with a blank identifier in main.go to ensure
// migrations are registered at startup.
package migrations
