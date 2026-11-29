// Package ids generates time-ordered UUID v7 identifiers (backend-generated, SRS §5).
package ids

import "github.com/google/uuid"

// ID is a UUID. Modules MAY define named types over it for clarity.
type ID = uuid.UUID

// New returns a new UUID v7. It panics only if the system random source fails.
func New() ID { return uuid.Must(uuid.NewV7()) }

// Parse parses a UUID string.
func Parse(s string) (ID, error) { return uuid.Parse(s) }
