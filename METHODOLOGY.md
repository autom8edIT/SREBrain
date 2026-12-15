# The `X + Y = Z` Diagnostic Methodology

Most built-in troubleshooters and generic AI assistants fail the same way: they skip straight to blind repair checklists (*"flush DNS, reset Winsock, reinstall drivers, reboot"*) without ever proving which layer actually broke.

SREBrain is built around deterministic layer isolation — **`X + Y = Z`**:
when you measure **X** (what the lower layer actually does on the wire/hardware) and **Y** (what the upper OS/application layer observes), **Z** (the exact root cause) falls out automatically without guessing.

## 1. Separate layers before touching a single setting

| Layer | Question to prove with a read-only probe | SREBrain check |
|---|---|---|
| **Hardware / RF / Link** | Is the physical radio, adapter, or link healthy (`RSSI`, `rfkill`, driver state)? | `wifi-bt-radio`, `network` |
| **TCP/IP & Bindings** | Is loopback alive, and is `ms_tcpip` bound cleanly to the active NIC? | `icmp-loopback`, `nic-tcpip`, `routes` |
| **Name Resolution** | Can the local resolver answer `localhost` and configured resolvers? | `dns`, `dns-self` |
| **OS Services & Providers** | Are required services actually serving queries (not just `Running` in SCM)? | `failed-services`, `wmi-health`, `systemd-health` |
| **Sockets & Identity** | Who owns the listening port and what exact OS build/UBR is running? | `listeners`, `os` |

## 2. Never run a repair cocktail

1. **Diagnose first** — every check produces an immutable SHA-256 evidence receipt.
2. **Plan explicitly** — name one allowlisted action, target, and written reasoning (`srebrain plan`).
3. **Bound authority** — grant a time- and run-capped operator lease (`srebrain lease grant`).
4. **Apply + Verify + Rollback** — `srebrain apply` refuses to declare success unless its postcondition check passes; a failed verifier triggers automatic rollback.
5. **Audit** — every execution appends to a SHA-256 hash-chained ledger (`srebrain audit verify`).

## Real-world reference investigations

- **Windows Bluetooth on the raw HCI wire:** isolating controller slot contention vs. a loose RF antenna via `bthport.sys` ETW + `-35 dB` Wi-Fi RSSI diff instead of reinstalling drivers (`https://autom8ed.me/case-studies/windows-bluetooth-hci/`).
- **WMI/CIM recovery without re-imaging:** checking `winmgmt` SCM state separately from `Win32_OperatingSystem` provider queries before bounded dependency-ordered restart.
