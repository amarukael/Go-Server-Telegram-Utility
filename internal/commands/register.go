package commands

import (
	"fmt"
	"strings"
	"time"

	"Go-Server-Telegram-Utility/internal/config"

	tele "gopkg.in/telebot.v3"
)

type Handler struct {
	Bot       *tele.Bot
	Config    *config.Config
	StartTime time.Time
}

func NewHandler(bot *tele.Bot, cfg *config.Config) *Handler {
	return &Handler{
		Bot:       bot,
		Config:    cfg,
		StartTime: time.Now(),
	}
}

func (h *Handler) Register() {
	h.Bot.Handle("/start", h.Help)
	h.Bot.Handle("/help", h.Help)
	h.Bot.Handle("/ping", h.Ping)
	h.Bot.Handle("/usage", h.Usage)
	h.Bot.Handle("/top", h.Top)
	h.Bot.Handle("/net", h.Net)
	h.Bot.Handle("/docker", h.Docker)
	h.Bot.Handle("/logs", h.Logs)
	h.Bot.Handle("/cmd", h.Cmd)

	h.RegisterCallbacks()
}

func (h *Handler) IsAuthorized(c tele.Context) bool {
	return c.Sender() != nil && c.Sender().ID == h.Config.AuthorizedID
}

func (h *Handler) Unauthorized(c tele.Context) error {
	user := c.Sender()

	username := "unknown"
	firstName := "unknown"
	userID := int64(0)

	if user != nil {
		userID = user.ID

		if user.Username != "" {
			username = "@" + user.Username
		}

		if user.FirstName != "" {
			firstName = user.FirstName
		}
	}

	alertText := fmt.Sprintf(
		"🚨 *Unauthorized Access Detected*\n\n"+
			"👤 Name: `%s`\n"+
			"📛 Username: `%s`\n"+
			"🆔 Telegram ID: `%d`\n"+
			"💬 Chat ID: `%d`\n"+
			"🕒 Time: `%s`",
		escapeMarkdown(firstName),
		username,
		userID,
		c.Chat().ID,
		time.Now().Format("2006-01-02 15:04:05"),
	)

	recipient := &tele.User{
		ID: h.Config.AuthorizedID,
	}

	_, _ = h.Bot.Send(
		recipient,
		alertText,
		markdown(),
	)

	return c.Send(
		"⛔ *Unauthorized*\n\nKamu tidak punya akses ke bot ini.",
		markdown(),
	)
}

func markdown() *tele.SendOptions {
	return &tele.SendOptions{
		ParseMode: tele.ModeMarkdown,
	}
}

func escapeMarkdown(text string) string {
	replacer := strings.NewReplacer(
		"_", "\\_",
		"*", "\\*",
		"`", "\\`",
		"[", "\\[",
	)

	return replacer.Replace(text)
}

func trimTelegram(text string, limit int) string {
	if len(text) <= limit {
		return text
	}

	return text[:limit] + "\n\n...output dipotong"
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)

	days := d / (24 * time.Hour)
	d -= days * 24 * time.Hour

	hours := d / time.Hour
	d -= hours * time.Hour

	minutes := d / time.Minute
	d -= minutes * time.Minute

	seconds := d / time.Second

	return fmt.Sprintf("%dd %dh %dm %ds", days, hours, minutes, seconds)
}

func formatBytes(b uint64) string {
	const unit = 1024

	if b < unit {
		return fmt.Sprintf("%d B", b)
	}

	div := uint64(unit)
	exp := 0

	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.2f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}