//go:build linux

package linux

import (
	"github.com/autom8edIT/SREBrain/internal/backend"
	"github.com/autom8edIT/SREBrain/internal/core"
)

func New() (core.Backend, error) {
	return backend.NewReadOnly("linux", []backend.Command{
		{
			ID:          "dns",
			Description: "Resolver configuration and per-link DNS state",
			Executable:  "resolvectl",
			Arguments:   []string{"status"},
		},
		{
			ID:          "failed-services",
			Description: "Failed systemd service units",
			Executable:  "systemctl",
			Arguments:   []string{"--failed", "--type=service", "--no-pager", "--plain"},
		},
		{
			ID:          "listeners",
			Description: "Listening TCP and UDP sockets with processes",
			Executable:  "ss",
			Arguments:   []string{"-lntup"},
		},
		{
			ID:          "network",
			Description: "Network links and assigned addresses",
			Executable:  "ip",
			Arguments:   []string{"-details", "-statistics", "address", "show"},
		},
		{
			ID:          "os",
			Description: "Kernel and operating-system identity",
			Executable:  "uname",
			Arguments:   []string{"-a"},
		},
		{
			ID:          "routes",
			Description: "Active route table",
			Executable:  "ip",
			Arguments:   []string{"route", "show"},
		},
	})
}
