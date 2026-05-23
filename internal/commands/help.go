package commands

import tele "gopkg.in/telebot.v3"

func (h *Handler) Help(c tele.Context) error {
	if !h.IsAuthorized(c) {
		return h.Unauthorized(c)
	}

	menu := &tele.ReplyMarkup{}

	btnUsage := menu.Data("📊 Usage", "usage")
	btnPing := menu.Data("🏓 Ping", "ping")
	btnTop := menu.Data("🔥 Top", "top")
	btnNet := menu.Data("🌐 Network", "net")
	btnDocker := menu.Data("🐳 Docker", "docker")
	btnHelp := menu.Data("📚 Help", "help")

	menu.Inline(
		menu.Row(btnUsage, btnPing),
		menu.Row(btnTop, btnNet),
		menu.Row(btnDocker, btnHelp),
	)

	text := "🤖 *Server Utility Bot*\n\n" +
		"Command tersedia:\n\n" +
		"🏓 `/ping` - cek latency dan uptime\n" +
		"📊 `/usage` - cek CPU, RAM, disk\n" +
		"🔥 `/top` - proses paling berat\n" +
		"🌐 `/net` - info network\n" +
		"🐳 `/docker` - status container Docker\n" +
		"📜 `/logs service` - baca journalctl service\n" +
		"🖥️ `/cmd command` - jalankan CLI whitelist\n\n" +
		"Pilih menu cepat di bawah ini 👇"

	return c.Send(text, menu, markdown())
}