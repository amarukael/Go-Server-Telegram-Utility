package commands

import (
	"fmt"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	tele "gopkg.in/telebot.v3"
)

func (h *Handler) Usage(c tele.Context) error {
	if !h.IsAuthorized(c) {
		return h.Unauthorized(c)
	}

	cpuPercent, err := cpu.Percent(time.Second, false)
	if err != nil || len(cpuPercent) == 0 {
		return c.Send("❌ Gagal membaca CPU usage.")
	}

	vm, err := mem.VirtualMemory()
	if err != nil {
		return c.Send("❌ Gagal membaca RAM usage.")
	}

	du, err := disk.Usage("/")
	if err != nil {
		return c.Send("❌ Gagal membaca Disk usage.")
	}

	response := fmt.Sprintf(
		"📊 *Server Usage*\n\n"+
			"🧠 *CPU*\n"+
			"├ Usage: `%.2f%%`\n"+
			"└ Core: `%d CPU`\n\n"+
			"💾 *RAM*\n"+
			"├ Used: `%s`\n"+
			"├ Total: `%s`\n"+
			"└ Usage: `%.2f%%`\n\n"+
			"📦 *Disk*\n"+
			"├ Used: `%s`\n"+
			"├ Total: `%s`\n"+
			"└ Usage: `%.2f%%`\n\n"+
			"⏱️ *Bot Uptime*\n"+
			"`%s`",
		cpuPercent[0],
		runtime.NumCPU(),
		formatBytes(vm.Used),
		formatBytes(vm.Total),
		vm.UsedPercent,
		formatBytes(du.Used),
		formatBytes(du.Total),
		du.UsedPercent,
		formatDuration(time.Since(h.StartTime)),
	)

	return c.Send(response, markdown())
}