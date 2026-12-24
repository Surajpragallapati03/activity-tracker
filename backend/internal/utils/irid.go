package utils

import "strings"

// NormalizeIRID is the single canonical form for IR IDs across the backend:
// uppercase, trimmed. Used wherever an IR ID is written, compared, or used
// as a filter, so storage and comparisons are always consistent regardless
// of how a caller typed it.
func NormalizeIRID(irID string) string {
	return strings.ToUpper(strings.TrimSpace(irID))
}
