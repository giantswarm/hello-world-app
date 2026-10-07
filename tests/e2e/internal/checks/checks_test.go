package checks

import "testing"

func TestChartLabel(t *testing.T) {
	tests := []struct {
		version string
		want    string
	}{
		{version: "3.2.3", want: "hello-world-3.2.3"},
		{version: "v3.2.3", want: "hello-world-3.2.3"},
		{version: "3.2.3+build.1", want: "hello-world-3.2.3_build.1"},
		// Expected values rendered with `helm template`.
		{
			version: "3.2.4-0123456789abcdef0123456789abcdef01234567890abcdef",
			want:    "hello-world-3.2.4-0123456789abcdef0123456789abcdef01234567890ab",
		},
		{
			version: "3.2.4-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa-b",
			want:    "hello-world-3.2.4-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		},
	}
	for _, tt := range tests {
		if got := chartLabel(tt.version); got != tt.want {
			t.Errorf("chartLabel(%q) = %q, want %q", tt.version, got, tt.want)
		}
	}
}
