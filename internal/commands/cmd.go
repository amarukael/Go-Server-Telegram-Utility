package commands

import (
	"fmt"
	"strings"
	"time"

	tele "gopkg.in/telebot.v3"
)

var allowedCommandPrefixes = []string{
	"ls",
	"pwd",
	"whoami",
	"uptime",
	"df",
	"free",
	"date",
	"docker ps",
	"git status",
}

func (h *Handler) Cmd(c tele.Context) error {
	if !h.IsAuthorized(c) {
		return h.Unauthorized(c)
	}

	command := strings.TrimSpace(strings.TrimPrefix(c.Text(), "/cmd"))

	if command == "" {
		return c.Send(
			"🖥️ *Simple CLI*\n\n"+
				"Contoh:\n"+
				"`/cmd ls -lah`\n"+
				"`/cmd uptime`\n"+
				"`/cmd df -h`\n\n"+
				"Command yang diizinkan:\n"+
				"`ls`, `pwd`, `whoami`, `uptime`, `df`, `free`, `date`, `docker ps`, `git status`",
			markdown(),
		)
	}

	if !isAllowedCommand(command) {
		return c.Send("⛔ Command tidak diizinkan oleh whitelist.")
	}

	output := trimTelegram(runShell(command, 10*time.Second), 3500)

	response := fmt.Sprintf(
		"🖥️ *Command Executed*\n\n"+
			"📌 Command:\n`%s`\n\n"+
			"📤 Output:\n```bash\n%s\n```",
		escapeMarkdown(command),
		output,
	)

	return c.Send(response, markdown())
}

func isAllowedCommand(command string) bool {
	command = strings.TrimSpace(command)

	for _, prefix := range allowedCommandPrefixes {
		if command == prefix || strings.HasPrefix(command, prefix+" ") {
			return true
		}
	}

	return false
}