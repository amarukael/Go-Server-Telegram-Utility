package monitor

import (
	"fmt"
	"time"

	"Go-Server-Telegram-Utility/internal/config"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	tele "gopkg.in/telebot.v3"
)

func Start(bot *tele.Bot, cfg *config.Config) {
	ticker := time.NewTicker(cfg.AlertInterval)
	defer ticker.Stop()

	var lastCPUAlert time.Time
	var lastRAMAlert time.Time
	var lastDiskAlert time.Time

	for range ticker.C {
		cpuPercent, _ := cpu.Percent(time.Second, false)
		vm, _ := mem.VirtualMemory()
		du, _ := disk.Usage("/")

		now := time.Now()
		cooldown := 10 * time.Minute

		if len(cpuPercent) > 0 &&
			cpuPercent[0] >= cfg.AlertCPUThreshold &&
			now.Sub(lastCPUAlert) > cooldown {
			sendAlert(bot, cfg.AuthorizedID, fmt.Sprintf(
				"🚨 *High CPU Usage*\n\n🧠 CPU: `%.2f%%`\n⚠️ Threshold: `%.2f%%`",
				cpuPercent[0],
				cfg.AlertCPUThreshold,
			))

			lastCPUAlert = now
		}

		if vm != nil &&
			vm.UsedPercent >= cfg.AlertRAMThreshold &&
			now.Sub(lastRAMAlert) > cooldown {
			sendAlert(bot, cfg.AuthorizedID, fmt.Sprintf(
				"🚨 *High RAM Usage*\n\n💾 RAM: `%.2f%%`\n⚠️ Threshold: `%.2f%%`",
				vm.UsedPercent,
				cfg.AlertRAMThreshold,
			))

			lastRAMAlert = now
		}

		if du != nil &&
			du.UsedPercent >= cfg.AlertDiskThreshold &&
			now.Sub(lastDiskAlert) > cooldown {
			sendAlert(bot, cfg.AuthorizedID, fmt.Sprintf(
				"🚨 *High Disk Usage*\n\n📦 Disk: `%.2f%%`\n⚠️ Threshold: `%.2f%%`",
				du.UsedPercent,
				cfg.AlertDiskThreshold,
			))

			lastDiskAlert = now
		}
	}
}

func sendAlert(bot *tele.Bot, userID int64, text string) {
	recipient := &tele.User{ID: userID}

	_, _ = bot.Send(recipient, text, &tele.SendOptions{
		ParseMode: tele.ModeMarkdown,
	})
}