package utils

import "html"

// SanitizeString escapes special characters in a string for use in HTML.
func SanitizeString(s string) string {
	return html.EscapeString(s)
}
