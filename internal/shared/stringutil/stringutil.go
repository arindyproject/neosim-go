package stringutil

import "strings"

// TrimOrNil trims leading/trailing whitespace and returns nil if empty.
func TrimOrNil(v *string) *string {
	if v == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*v)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
