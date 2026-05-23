package commands

import (
	"fmt"
	"strings"
	"time"

	tele "gopkg.in/telebot.v3"
)

func (h *Handler) Logs(c tele.Context) error {
	if !h.IsAuthorized(c) {
		return h.Unauthorized(c)
	}

	service := strings.TrimSpace(strings.TrimPrefix(c.Text(), "/logs"))
	if service == "" {
		return c.Send("📜 *Logs*\n\nContoh:\n`/logs nginx`\n`/logs docker`", markdown())
	}

	service = sanitizeServiceName(service)
	if service == "" {
		return c.Send("❌ Nama service tidak valid.")
	}

	cmd := fmt.Sprintf("journalctl -u %s -n 40 --no-pager", service)
	output := trimTelegram(runShell(cmd, 8*time.Second), 3500)

	return c.Send(fmt.Sprintf(
		"📜 *Logs:* `%s`\n\n```bash\n%s\n```",
		escapeMarkdown(service),
		output,
	), markdown())
}

func sanitizeServiceName(input string) string {
	input = strings.TrimSpace(input)
	input = strings.Fields(input)[0]

	var b strings.Builder

	for _, r := range input {
		if r >= 'a' && r <= 'z' ||
			r >= 'A' && r <= 'Z' ||
			r >= '0' && r <= '9' ||
			r == '-' ||
			r == '_' ||
			r == '.' {
			b.WriteRune(r)
		}
	}

	return b.String()
}