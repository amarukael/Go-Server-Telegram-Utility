package commands

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/host"
	tele "gopkg.in/telebot.v3"
)

func (h *Handler) Ping(c tele.Context) error {
	if !h.IsAuthorized(c) {
		return h.Unauthorized(c)
	}

	start := time.Now()

	msg, err := h.Bot.Send(c.Chat(), "🏓 Pinging server...")
	if err != nil {
		return err
	}

	latency := time.Since(start).Round(time.Millisecond)

	serverUptime, err := host.Uptime()
	if err != nil {
		serverUptime = 0
	}

	botUptime := time.Since(h.StartTime)

	response := fmt.Sprintf(
		"🏓 *Pong!*\n\n"+
			"⚡ *Latency:* `%s`\n"+
			"🤖 *Bot Uptime:* `%s`\n"+
			"🖥️ *Server Uptime:* `%s`",
		latency,
		formatDuration(botUptime),
		formatDuration(time.Duration(serverUptime)*time.Second),
	)

	_, err = h.Bot.Edit(msg, response, markdown())
	return err
}