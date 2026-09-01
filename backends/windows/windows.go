//go:build windows

package windows

import (
	"os/exec"

	"github.com/autom8edIT/SREBrain/internal/backend"
	"github.com/autom8edIT/SREBrain/internal/core"
)

func New() (core.Backend, error) {
	powerShell := "powershell.exe"
	if path, err := exec.LookPath("pwsh"); err == nil {
		powerShell = path
	}

	return backend.NewReadOnly("windows", []backend.Command{
		{
			ID:          "dns",
			Description: "DNS client server configuration",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "Get-DnsClientServerAddress | Select-Object InterfaceAlias,AddressFamily,ServerAddresses | ConvertTo-Json -Depth 4"},
		},
		{
			ID:          "failed-services",
			Description: "Automatic services that are not running",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "Get-CimInstance Win32_Service | Where-Object { $_.StartMode -eq 'Auto' -and $_.State -ne 'Running' } | Select-Object Name,State,StartMode,ExitCode | ConvertTo-Json -Depth 3"},
		},
		{
			ID:          "listeners",
			Description: "Listening TCP endpoints and owning processes",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "Get-NetTCPConnection -State Listen | Select-Object LocalAddress,LocalPort,OwningProcess | Sort-Object LocalPort | ConvertTo-Json -Depth 3"},
		},
		{
			ID:          "network",
			Description: "IP configuration and adapter state",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "Get-NetIPConfiguration | Select-Object InterfaceAlias,InterfaceDescription,NetProfile,IPv4Address,IPv6Address,IPv4DefaultGateway,DNSServer | ConvertTo-Json -Depth 6"},
		},
		{
			ID:          "os",
			Description: "Operating-system identity and version",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "Get-ComputerInfo | Select-Object WindowsProductName,WindowsVersion,OsBuildNumber,OsArchitecture | ConvertTo-Json"},
		},
		{
			ID:          "routes",
			Description: "Active IPv4 route table",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "Get-NetRoute -AddressFamily IPv4 | Select-Object DestinationPrefix,NextHop,RouteMetric,InterfaceAlias | Sort-Object RouteMetric | ConvertTo-Json -Depth 3"},
		},
	})
}
