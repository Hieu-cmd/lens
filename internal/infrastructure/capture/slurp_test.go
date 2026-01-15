package capture

import (
	"testing"

	"github.com/Hieu-cmd/lens/internal/domain"
)

func TestParseGeometry(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    *domain.Geometry
		wantErr bool
	}{
		{
			name:  "valid geometry",
			input: "100,200 800x600",
			want: &domain.Geometry{
				X:      100,
				Y:      200,
				Width:  800,
				Height: 600,
			},
			wantErr: false,
		},
		{
			name:  "origin geometry",
			input: "0,0 1920x1080",
			want: &domain.Geometry{
				X:      0,
				Y:      0,
				Width:  1920,
				Height: 1080,
			},
			wantErr: false,
		},
		{
			name:    "empty string",
			input:   "",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "missing dimensions",
			input:   "100,200",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid format",
			input:   "100x200 800,600",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "non-numeric values",
			input:   "abc,def 800x600",
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseGeometry(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseGeometry() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if got.X != tt.want.X || got.Y != tt.want.Y ||
					got.Width != tt.want.Width || got.Height != tt.want.Height {
					t.Errorf("parseGeometry() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}
