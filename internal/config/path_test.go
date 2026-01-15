package config

import (
	"testing"
	"time"
)

func TestExpandPattern(t *testing.T) {
	// Fixed time for testing: 2026-01-15 09:30:45
	testTime := time.Date(2026, 1, 15, 9, 30, 45, 0, time.UTC)

	tests := []struct {
		name    string
		pattern string
		want    string
	}{
		{
			name:    "default pattern",
			pattern: "Lens/%y-%mo/Lens_%y-%mo-%d_%h-%mi-%s",
			want:    "Lens/2026-01/Lens_2026-01-15_09-30-45",
		},
		{
			name:    "simple date",
			pattern: "%y/%mo/%d",
			want:    "2026/01/15",
		},
		{
			name:    "time only",
			pattern: "%h:%mi:%s",
			want:    "09:30:45",
		},
		{
			name:    "no tokens",
			pattern: "screenshot",
			want:    "screenshot",
		},
		{
			name:    "empty pattern",
			pattern: "",
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExpandPattern(tt.pattern, testTime)
			if got != tt.want {
				t.Errorf("ExpandPattern() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGeneratePath(t *testing.T) {
	testTime := time.Date(2026, 1, 15, 9, 30, 45, 0, time.UTC)

	got := GeneratePath("/home/user/Pictures", "Lens/%y-%mo/screenshot", "png", testTime)
	want := "/home/user/Pictures/Lens/2026-01/screenshot.png"

	if got != want {
		t.Errorf("GeneratePath() = %q, want %q", got, want)
	}
}
