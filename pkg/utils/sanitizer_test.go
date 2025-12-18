package utils

import "testing"

func TestSanitizeString(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{
			name: "Test with special characters",
			s:    "<script>alert('XSS')</script>",
			want: "&lt;script&gt;alert(&#39;XSS&#39;)&lt;/script&gt;",
		},
		{
			name: "Test with no special characters",
			s:    "Hello, world!",
			want: "Hello, world!",
		},
		{
			name: "Test with empty string",
			s:    "",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SanitizeString(tt.s); got != tt.want {
				t.Errorf("SanitizeString() = %v, want %v", got, tt.want)
			}
		})
	}
}