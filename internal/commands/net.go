package commands

import (
	"fmt"
	"net"
	"strings"

	gnet "github.com/shirou/gopsutil/v4/net"
	tele "gopkg.in/telebot.v3"
)

func (h *Handler) Net(c tele.Context) error {
	if !h.IsAuthorized(c) {
		return h.Unauthorized(c)
	}

	counters, err := gnet.IOCounters(false)
	if err != nil || len(counters) == 0 {
		return c.Send("❌ Gagal membaca network usage.")
	}

	ips := localIPs()

	response := fmt.Sprintf(
		"🌐 *Network*\n\n"+
			"⬇️ RX: `%s`\n"+
			"⬆️ TX: `%s`\n\n"+
			"📡 *Local IP*\n%s",
		formatBytes(counters[0].BytesRecv),
		formatBytes(counters[0].BytesSent),
		ips,
	)

	return c.Send(response, markdown())
}

func localIPs() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "`unknown`"
	}

	var ips []string

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP.IsLoopback() {
				continue
			}

			ip := ipNet.IP.To4()
			if ip == nil {
				continue
			}

			ips = append(ips, fmt.Sprintf("├ `%s`: `%s`", iface.Name, ip.String()))
		}
	}

	if len(ips) == 0 {
		return "`unknown`"
	}

	return strings.Join(ips, "\n")
}