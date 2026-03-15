// internal.go
package nws

import "time"

// derefString returns the string value of s, or "" if s is nil.
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// parseTime parses an RFC3339 time string.
// Returns zero time.Time on error — callers should treat zero as "unknown" not "epoch".
func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// parseTimePtr parses an RFC3339 time string pointer. Returns nil if s is nil or unparseable.
func parseTimePtr(s *string) *time.Time {
	if s == nil {
		return nil
	}
	t, err := time.Parse(time.RFC3339, *s)
	if err != nil {
		return nil
	}
	return &t
}
