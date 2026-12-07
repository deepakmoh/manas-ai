package config

import (
	"os"
	"testing"
)

func TestPort(t *testing.T) {
	tests := []struct {
		name      string
		port      string
		wantPort  string
		unsetPort bool
	}{
		{
			name:      "Default Port",
			port:      "",
			wantPort:  "8080",
			unsetPort: true,
		},
		{
			name:      "Custom Port",
			port:      "9090",
			wantPort:  "9090",
			unsetPort: false,
		},
		{
			name:      "Empty Port",
			port:      "",
			wantPort:  "8080",
			unsetPort: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			t.Setenv("PORT", tt.port)

			if tt.unsetPort {
				if err := os.Unsetenv("PORT"); err != nil {
					t.Fatalf("Failed to unset PORT: %v", err)
				}
			}

			cfg := Load()
			if cfg.ServerPort != tt.wantPort {
				t.Errorf("Expected port %s, got %s", tt.wantPort, cfg.ServerPort)
			}

		})
	}
}
