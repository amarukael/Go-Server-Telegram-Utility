package commands

import (
	"context"
	"os/exec"
	"strings"
	"time"

	tele "gopkg.in/telebot.v3"
)

func (h *Handler) Docker(c tele.Context) error {
	if !h.IsAuthorized(c) {
		return h.Unauthorized(c)
	}

	output := runShell("docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'", 8*time.Second)
	output = trimTelegram(output, 3500)

	return c.Send("🐳 *Docker Containers*\n\n```bash\n"+output+"\n```", markdown())
}

func runShell(command string, timeout time.Duration) string {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	output, err := cmd.CombinedOutput()
	result := strings.TrimSpace(string(output))

	if ctx.Err() == context.DeadlineExceeded {
		return result + "\nCommand timeout"
	}

	if err != nil {
		if result == "" {
			return err.Error()
		}

		return result + "\nError: " + err.Error()
	}

	if result == "" {
		return "Tidak ada output."
	}

	return result
}