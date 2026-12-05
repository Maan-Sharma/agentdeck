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

func (c *Client) CreateSession(
	ctx context.Context,
	name string,
	directory string,
) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("session name cannot be empty")
	}

	if strings.TrimSpace(directory) == "" {
		return fmt.Errorf("session directory cannot be empty")
	}

	_, err := c.run(
		ctx,
		"new-session",
		"-d",
		"-s", name,
		"-c", directory,
	)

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

	result := strings.TrimRight(string(output), "\r\n")
	if result == "" {
		return []Session{}, nil
	}

	lines := strings.Split(result, "\n")
	sessions := make([]Session, 0, len(lines))

	for _, line := range lines {
		session, err := parseSessionLine(line)
		if err != nil {
			return nil, fmt.Errorf("parse tmux session: %w", err)
		}

		sessions = append(sessions, session)
	}

	return sessions, nil
}

func (c *Client) SendKeys(
	ctx context.Context,
	sessionName string,
	keys ...string,
) error {
	if strings.TrimSpace(sessionName) == "" {
		return fmt.Errorf("session name cannot be empty")
	}

	if len(keys) == 0 {
		return fmt.Errorf("at least one key or command is required")
	}

	args := []string{
		"send-keys",
		"-t",
		sessionName,
	}

	args = append(args, keys...)

	_, err := c.run(ctx, args...)
	if err != nil {
		return fmt.Errorf(
			"send keys to tmux session %q: %w",
			sessionName,
			err,
		)
	}

	return nil
}

func (c *Client) CapturePane(
	ctx context.Context,
	sessionName string,
) (string, error) {
	if strings.TrimSpace(sessionName) == "" {
		return "", fmt.Errorf("session name cannot be empty")
	}

	output, err := c.run(
		ctx,
		"capture-pane",
		"-t", sessionName,
		"-p",
		"-S", "-100",
	)

	if err != nil {
		return "", fmt.Errorf(
			"capture output from tmux session %q: %w",
			sessionName,
			err,
		)
	}

	return string(output), nil
}

func (c *Client) KillSession(
	ctx context.Context,
	sessionName string,
) error {
	if strings.TrimSpace(sessionName) == "" {
		return fmt.Errorf("session name cannot be empty")
	}

	_, err := c.run(
		ctx,
		"kill-session",
		"-t",
		sessionName,
	)

	if err != nil {
		return fmt.Errorf(
			"kill tmux session %q: %w",
			sessionName,
			err,
		)
	}

	return nil
}

func (c *Client) GetSession(
	ctx context.Context,
	sessionName string,
) (Session, error) {
	if strings.TrimSpace(sessionName) == "" {
		return Session{}, fmt.Errorf("session name cannot be empty")
	}

	format := "#{session_id}|#{session_windows}|#{session_attached}|#{session_name}"

	output, err := c.run(
		ctx,
		"display-message",
		"-p",
		"-t",
		sessionName,
		format,
	)
	if err != nil {
		return Session{}, fmt.Errorf(
			"get tmux session %q: %w",
			sessionName,
			err,
		)
	}

	session, err := parseSessionLine(string(output))
	if err != nil {
		return Session{}, fmt.Errorf("parse tmux session: %w", err)
	}

	return session, nil
}

func parseSessionLine(line string) (Session, error) {
	fields := strings.SplitN(strings.TrimSpace(line), "|", 4)

	if len(fields) != 4 {
		return Session{}, fmt.Errorf("invalid tmux session output: %q", line)
	}

	windows, err := strconv.Atoi(fields[1])
	if err != nil {
		return Session{}, fmt.Errorf("parse window count: %w", err)
	}

	if fields[2] != "0" && fields[2] != "1" {
		return Session{}, fmt.Errorf("invalid attached state: %q", fields[2])
	}

	return Session{
		ID:       fields[0],
		Windows:  windows,
		Attached: fields[2] == "1",
		Name:     fields[3],
	}, nil
}
