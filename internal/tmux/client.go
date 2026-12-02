package tmux

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type Session struct {
	Name     string
	ID       string
	Windows  int
	Attached bool
}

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

func (c *Client) ListSessions(ctx context.Context) ([]Session, error) {
	format := "#{session_id}|#{session_windows}|#{session_attached}|#{session_name}"

	output, err := c.run(ctx, "list-sessions", "-F", format)
	if err != nil {
		return nil, fmt.Errorf("list tmux sessions: %w", err)
	}

	result := strings.TrimSpace(string(output))

	if result == "" {
		return []Session{}, nil
	}

	lines := strings.Split(result, "\n")
	sessions := make([]Session, 0, len(lines))

	for _, line := range lines {
		fields := strings.SplitN(strings.TrimSpace(line), "|", 4)

		if len(fields) != 4 {
			return nil, fmt.Errorf("invalid tmux session output: %q", line)
		}

		windows, err := strconv.Atoi(fields[1])
		if err != nil {
			return nil, fmt.Errorf(
				"parse window count for session %q: %w",
				fields[3],
				err,
			)
		}

		if fields[2] != "0" && fields[2] != "1" {
			return nil, fmt.Errorf(
				"invalid attached state for session %q: %q",
				fields[3],
				fields[2],
			)
		}

		sessions = append(sessions, Session{
			ID:       fields[0],
			Windows:  windows,
			Attached: fields[2] == "1",
			Name:     fields[3],
		})
	}

	return sessions, nil
}
