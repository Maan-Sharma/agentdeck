package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
)

type Config struct {
	Port       int
	Host       string
	Home       string
	TmuxSocket string
}

func Load() (Config, error) {
	// Read the port environment variable.
	port := os.Getenv("AGENTDECK_PORT")

	// Use the default port if no value is provided.
	if port == "" {
		port = "4100"
	}

	// Convert the port from string to integer.
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		return Config{}, fmt.Errorf("invalid AGENTDECK_PORT: %w", err)
	}

	if portNumber < 1 || portNumber > 65535 {
		return Config{}, fmt.Errorf(
			"AGENTDECK_PORT must be between 1 and 65535, got %d",
			portNumber,
		)
	}

	// Read the host environment variable.
	host := os.Getenv("AGENTDECK_HOST")

	// Use localhost if no host is provided.
	if host == "" {
		host = "127.0.0.1"
	}

	// Read the AgentDeck home directory environment variable.
	home := os.Getenv("AGENTDECK_HOME")

	// Use the user's home directory if no value is provided.
	if home == "" {
		userHome, err := os.UserHomeDir()
		if err != nil {
			return Config{}, fmt.Errorf("get user home directory: %w", err)
		}

		home = filepath.Join(userHome, ".agentdeck")
	}

	// Read the tmux socket environment variable.
	tmuxSocket := os.Getenv("AGENTDECK_TMUX_SOCKET")

	// Use the default socket name if none is provided.
	if tmuxSocket == "" {
		tmuxSocket = "agentdeck"
	}

	// Validate the socket name.
	valid, err := regexp.MatchString(`^[a-zA-Z0-9_-]{1,64}$`, tmuxSocket)
	if err != nil {
		return Config{}, fmt.Errorf("validate tmux socket name: %w", err)
	}

	if !valid {
		return Config{}, fmt.Errorf(
			"invalid AGENTDECK_TMUX_SOCKET: use 1-64 letters, numbers, underscores, or hyphens",
		)
	}

	// Return the configuration.
	return Config{
		Port:       portNumber,
		Host:       host,
		Home:       home,
		TmuxSocket: tmuxSocket,
	}, nil

}
