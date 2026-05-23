package commands

import (
	"fmt"
	"sort"
	"strings"

	"github.com/shirou/gopsutil/v4/process"
	tele "gopkg.in/telebot.v3"
)

type procInfo struct {
	PID    int32
	Name   string
	CPU    float64
	Memory float32
}

func (h *Handler) Top(c tele.Context) error {
	if !h.IsAuthorized(c) {
		return h.Unauthorized(c)
	}

	procs, err := process.Processes()
	if err != nil {
		return c.Send("❌ Gagal membaca process list.")
	}

	items := make([]procInfo, 0)

	for _, p := range procs {
		name, _ := p.Name()
		cpuPercent, _ := p.CPUPercent()
		memPercent, _ := p.MemoryPercent()

		if name == "" {
			name = "unknown"
		}

		items = append(items, procInfo{
			PID:    p.Pid,
			Name:   name,
			CPU:    cpuPercent,
			Memory: memPercent,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].CPU > items[j].CPU
	})

	limit := 8
	if len(items) < limit {
		limit = len(items)
	}

	var b strings.Builder
	b.WriteString("🔥 *Top Processes*\n\n")

	for i := 0; i < limit; i++ {
		b.WriteString(fmt.Sprintf(
			"%d. `%s`\n   PID: `%d` | CPU: `%.2f%%` | RAM: `%.2f%%`\n",
			i+1,
			escapeMarkdown(items[i].Name),
			items[i].PID,
			items[i].CPU,
			items[i].Memory,
		))
	}

	return c.Send(b.String(), markdown())
}