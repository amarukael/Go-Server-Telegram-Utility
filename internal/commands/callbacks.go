package commands

import tele "gopkg.in/telebot.v3"

func (h *Handler) RegisterCallbacks() {
	h.Bot.Handle(&tele.Btn{Unique: "usage"}, h.Usage)
	h.Bot.Handle(&tele.Btn{Unique: "ping"}, h.Ping)
	h.Bot.Handle(&tele.Btn{Unique: "top"}, h.Top)
	h.Bot.Handle(&tele.Btn{Unique: "net"}, h.Net)
	h.Bot.Handle(&tele.Btn{Unique: "docker"}, h.Docker)
	h.Bot.Handle(&tele.Btn{Unique: "help"}, h.Help)
}