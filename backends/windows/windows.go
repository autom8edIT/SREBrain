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

	return backend.NewVerified("windows", []backend.Command{
		{
			ID:          "dns",
			Description: "DNS client server configuration",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "Get-DnsClientServerAddress | Select-Object InterfaceAlias,AddressFamily,ServerAddresses | ConvertTo-Json -Depth 4"},
		},
		{
			ID:          "dns-self",
			Description: "Localhost DNS resolver probe (Layer 7 name resolution)",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "Resolve-DnsName -Name localhost -ErrorAction Stop | Select-Object Name,Type,IPAddress | ConvertTo-Json -Depth 3"},
		},
		{
			ID:          "failed-services",
			Description: "Automatic services that are not running",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "Get-CimInstance Win32_Service | Where-Object { $_.StartMode -eq 'Auto' -and $_.State -ne 'Running' } | Select-Object Name,State,StartMode,ExitCode | ConvertTo-Json -Depth 3"},
		},
		{
			ID:          "icmp-loopback",
			Description: "Loopback TCP/IP stack health probe (127.0.0.1)",
			Executable:  "ping.exe",
			Arguments:   []string{"-n", "2", "-w", "1000", "127.0.0.1"},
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
			ID:          "nic-tcpip",
			Description: "NIC to ms_tcpip binding audit (detects NDIS/TCP-IP binding drift before resets)",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "Get-NetAdapterBinding -ComponentID ms_tcpip | Select-Object Name,ComponentID,Enabled | ConvertTo-Json -Depth 3"},
		},
		{
			ID:          "os",
			Description: "Operating-system identity, build, and UBR revision",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "$cv = Get-ItemProperty 'HKLM:\\SOFTWARE\\Microsoft\\Windows NT\\CurrentVersion'; [pscustomobject]@{ ProductName=$cv.ProductName; EditionID=$cv.EditionID; DisplayVersion=$cv.DisplayVersion; Build=$cv.CurrentBuildNumber; UBR=$cv.UBR } | ConvertTo-Json"},
		},
		{
			ID:          "routes",
			Description: "Active IPv4 route table",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "Get-NetRoute -AddressFamily IPv4 | Select-Object DestinationPrefix,NextHop,RouteMetric,InterfaceAlias | Sort-Object RouteMetric | ConvertTo-Json -Depth 3"},
		},
		{
			ID:          "wifi-bt-radio",
			Description: "Wireless/Bluetooth adapter driver state and Wi-Fi RSSI baseline (RF layer isolation)",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "$bt = @(Get-PnpDevice -Class Bluetooth -ErrorAction SilentlyContinue | Select-Object Status,FriendlyName,InstanceId); $wlan = (& netsh.exe wlan show interfaces 2>$null) -join \"`n\"; [pscustomobject]@{ bluetooth=$bt; wlan=$wlan } | ConvertTo-Json -Depth 4"},
		},
		{
			ID:          "wmi-health",
			Description: "Windows Management Instrumentation (winmgmt) SCM state + live CIM provider query",
			Executable:  powerShell,
			Arguments:   []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "$svc = Get-Service winmgmt -ErrorAction Stop; $os = Get-CimInstance Win32_OperatingSystem -ErrorAction Stop | Select-Object Caption,BuildNumber; [pscustomobject]@{ service=$svc.Name; status=[string]$svc.Status; cim_ok=$true; os=$os } | ConvertTo-Json -Depth 4"},
		},
	}, []backend.ActionSpec{
		{
			ID:             "dns-flush",
			Description:    "Flush Windows DNS client resolver cache and verify localhost resolution",
			RequiresTarget: false,
			VerifyCheck:    "dns-self",
			BuildApply: func(_ string) (string, []string, error) {
				return "ipconfig.exe", []string{"/flushdns"}, nil
			},
			BuildVerify: func(_ string) (string, []string, error) {
				return powerShell, []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "Resolve-DnsName -Name localhost -ErrorAction Stop | Out-Null; Write-Output 'dns-self ok'"}, nil
			},
		},
		{
			ID:             "service-recover",
			Description:    "Start a stopped Windows service via SCM and verify Running status (rolls back on failed check)",
			RequiresTarget: true,
			VerifyCheck:    "service-running",
			BuildApply: func(target string) (string, []string, error) {
				if err := backend.ValidateSafeTarget(target); err != nil {
					return "", nil, err
				}
				return "sc.exe", []string{"start", target}, nil
			},
			BuildVerify: func(target string) (string, []string, error) {
				if err := backend.ValidateSafeTarget(target); err != nil {
					return "", nil, err
				}
				return powerShell, []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command",
					"$s = Get-Service -Name '" + target + "' -ErrorAction Stop; if ($s.Status -ne 'Running') { exit 1 }; Write-Output ('Running:' + $s.Name)"}, nil
			},
			BuildRollback: func(target string) (string, []string, error) {
				if err := backend.ValidateSafeTarget(target); err != nil {
					return "", nil, err
				}
				return "sc.exe", []string{"stop", target}, nil
			},
		},
	})
}
