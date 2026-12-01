package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("AGENTDECK_PORT", "")
	t.Setenv("AGENTDECK_HOST", "")
	t.Setenv("AGENTDECK_HOME", "")
	t.Setenv("AGENTDECK_TMUX_SOCKET", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	userHome, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("could not get user home: %v", err)
	}

	if cfg.Port != 4100 {
		t.Errorf("expected port 4100, got %d", cfg.Port)
	}

	if cfg.Host != "127.0.0.1" {
		t.Errorf("expected host 127.0.0.1, got %s", cfg.Host)
	}

	expectedHome := filepath.Join(userHome, ".agentdeck")
	if cfg.Home != expectedHome {
		t.Errorf("expected home %s, got %s", expectedHome, cfg.Home)
	}

	if cfg.TmuxSocket != "agentdeck" {
		t.Errorf("expected tmux socket agentdeck, got %s", cfg.TmuxSocket)
	}
}

func TestLoadCustomConfig(t *testing.T) {
	t.Setenv("AGENTDECK_PORT", "5000")
	t.Setenv("AGENTDECK_HOST", "0.0.0.0")
	t.Setenv("AGENTDECK_HOME", "/tmp/agentdeck-test")
	t.Setenv("AGENTDECK_TMUX_SOCKET", "agentdeck_dev-1")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port != 5000 {
		t.Errorf("expected port 5000, got %d", cfg.Port)
	}

	if cfg.Host != "0.0.0.0" {
		t.Errorf("expected host 0.0.0.0, got %s", cfg.Host)
	}

	if cfg.Home != "/tmp/agentdeck-test" {
		t.Errorf("expected home /tmp/agentdeck-test, got %s", cfg.Home)
	}

	if cfg.TmuxSocket != "agentdeck_dev-1" {
		t.Errorf("expected socket agentdeck_dev-1, got %s", cfg.TmuxSocket)
	}

}
func TestLoadInvalidTmuxSocket(t *testing.T) {
	tests := []struct {
		name   string
		socket string
	}{
		{name: "contains spaces", socket: "agent deck"},
		{name: "contains slash", socket: "agent/deck"},
		{name: "too long", socket: strings.Repeat("a", 65)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("AGENTDECK_TMUX_SOCKET", tt.socket)

			_, err := Load()
			if err == nil {
				t.Fatal("expected an error for invalid tmux socket")
			}
		})
	}
}

func TestLoadPort(t *testing.T) {
	tests := []struct {
		name    string
		port    string
		want    int
		wantErr bool
	}{
		{name: "default port", port: "", want: 4100},
		{name: "custom port", port: "5000", want: 5000},
		{name: "port too high", port: "99999", wantErr: true},
		{name: "invalid port", port: "abc", wantErr: true},
		{name: "port zero", port: "0", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("AGENTDECK_PORT", tt.port)

			cfg, err := Load()

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if cfg.Port != tt.want {
				t.Errorf("expected port %d, got %d", tt.want, cfg.Port)
			}
		})
	}
}
