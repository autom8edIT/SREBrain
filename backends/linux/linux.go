//go:build linux

package linux

import (
	"github.com/autom8edIT/SREBrain/internal/backend"
	"github.com/autom8edIT/SREBrain/internal/core"
)

func New() (core.Backend, error) {
	return backend.NewVerified("linux", []backend.Command{
		{
			ID:          "dns",
			Description: "Resolver configuration and per-link DNS state",
			Executable:  "resolvectl",
			Arguments:   []string{"status"},
		},
		{
			ID:          "dns-self",
			Description: "Localhost resolver probe via NSS/getent",
			Executable:  "getent",
			Arguments:   []string{"hosts", "localhost"},
		},
		{
			ID:          "failed-services",
			Description: "Failed systemd service units",
			Executable:  "systemctl",
			Arguments:   []string{"--failed", "--type=service", "--no-pager", "--plain"},
		},
		{
			ID:          "icmp-loopback",
			Description: "Loopback TCP/IP stack health probe (127.0.0.1)",
			Executable:  "ping",
			Arguments:   []string{"-c", "2", "-W", "1", "127.0.0.1"},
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
		{
			ID:          "systemd-health",
			Description: "Overall systemd state probe",
			Executable:  "systemctl",
			Arguments:   []string{"is-system-running"},
		},
		{
			ID:          "wifi-bt-radio",
			Description: "Wireless/Bluetooth soft and hard RF kill state",
			Executable:  "rfkill",
			Arguments:   []string{"list"},
		},
	}, []backend.ActionSpec{
		{
			ID:             "dns-flush",
			Description:    "Flush systemd-resolved cache and verify localhost resolution",
			RequiresTarget: false,
			VerifyCheck:    "dns-self",
			BuildApply: func(_ string) (string, []string, error) {
				return "resolvectl", []string{"flush-caches"}, nil
			},
			BuildVerify: func(_ string) (string, []string, error) {
				return "getent", []string{"hosts", "localhost"}, nil
			},
		},
		{
			ID:             "service-recover",
			Description:    "Start a stopped systemd service and verify active state (rolls back on failed check)",
			RequiresTarget: true,
			VerifyCheck:    "systemd-active",
			BuildApply: func(target string) (string, []string, error) {
				if err := backend.ValidateSafeTarget(target); err != nil {
					return "", nil, err
				}
				return "systemctl", []string{"start", target}, nil
			},
			BuildVerify: func(target string) (string, []string, error) {
				if err := backend.ValidateSafeTarget(target); err != nil {
					return "", nil, err
				}
				return "systemctl", []string{"is-active", target}, nil
			},
			BuildRollback: func(target string) (string, []string, error) {
				if err := backend.ValidateSafeTarget(target); err != nil {
					return "", nil, err
				}
				return "systemctl", []string{"stop", target}, nil
			},
		},
	})
}
