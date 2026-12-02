package tmux

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type Client struct {
	socketName string
	binaryPath string
}

func New(socketName string) *Client {
	return &Client{
		socketName: socketName,
		binaryPath: "tmux",
	}
}

func (c *Client) run(ctx context.Context, args ...string) ([]byte, error) {
	tmuxArgs := make([]string, 0, len(args)+2)

	tmuxArgs = append(tmuxArgs, "-L", c.socketName)
	tmuxArgs = append(tmuxArgs, args...)

	cmd := exec.CommandContext(ctx, c.binaryPath, tmuxArgs...)

	output, err := cmd.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))

		if message != "" {
			return nil, fmt.Errorf("tmux command failed: %w: %s", err, message)
		}

		return nil, fmt.Errorf("tmux command failed: %w", err)
	}

	return output, nil
}

func (c *Client) Version(ctx context.Context) (string, error) {
	output, err := c.run(ctx, "-V")
	if err != nil {
		return "", fmt.Errorf("get tmux version: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}

func (c *Client) CreateSession(ctx context.Context, name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("session name cannot be empty")
	}

	_, err := c.run(ctx, "new-session", "-d", "-s", name)
	if err != nil {
		return fmt.Errorf("create tmux session %q: %w", name, err)
	}

	return nil
}
