// internal.go
package nws

import (
	"fmt"
	"time"
)

// derefString returns the string value of s, or "" if s is nil.
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// parseTime parses an RFC3339 time string.
// Returns an error if s is non-empty and cannot be parsed.
func parseTime(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("parseTime: %q: %w", s, err)
	}
	return t, nil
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
