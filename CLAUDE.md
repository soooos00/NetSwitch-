# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

NetSwitch is a network management daemon for OpenWrt devices that automatically handles campus network authentication and network switching for Wuxi University. It manages three network paths — campus WAN, WireGuard tunnel (lab), and 4G CPE — ensuring optimal connectivity throughout the day.

See README.md for full architecture and timing details.

## Common Commands

### Build
```bash
# Build for current architecture
go build -o netSwitch main.go

# Build for MIPS (OpenWrt typical architecture)
GOOS=linux GOARCH=mipsle GOMIPS=softfloat go build -o netSwitch main.go
```

### Run
```bash
# Run directly
go run main.go

# Run compiled binary
./netSwitch
```

## Architecture

### File Structure
- `main.go` — Main daemon: scheduling, time-based switching logic, `tryConnect()` connection flow
- `utils/connection.go` — Connection utilities: `IsConnected()`, `IsWanUp()`, `IsWGUp()`, `EnableLabNet()`, `IfAlive()` background monitor
- `utils/school-net.go` — Campus network portal authentication (Login/Logout)

### Core Functions

1. **Main Daemon** (`main.go`)
   - Schedules network checks based on time rules:
     - 1:00-6:19: No `work()` calls, `IfAlive()` goroutine still runs independently
     - 6:20-6:59: Check every minute for network restoration
     - Switch window (23:00 or 23:30): Check every second
     - Other times: Check every 5 minutes
   - Pre-enable: 22:59 (Mon-Thu, Sun) or 23:29 (Fri-Sat) runs `proxy on` + campus logout
   - `tryConnect()` flow: WG check → WAN check → connectivity check → switch/auth
   - `work()`: Wraps `tryConnect()` with up to 30 retries

2. **Connection Utilities** (`utils/connection.go`)
   - `IsConnected()`: Multi-target parallel TCP check (baidu.com, qq.com + IPs), 2+ successes = connected
   - `IsWanUp()`: Checks WAN interface via OpenWrt `ifstatus wan`, returns WanStatus with IPv4 and route info
   - `IsWGUp()`: Checks WireGuard interface via `ip link show wg`, looks for `,UP,` in output
   - `EnableLabNet()`: Toggles `/usr/bin/proxy on|off` for WG tunnel
   - `IfAlive()`: Background goroutine (every 1s):
     - If WG is up: skip ARP probing, only keepalive 4G CPE
     - Otherwise: ARP ping WAN gateway, restart WAN on 2 consecutive failures
     - Always: TCP dial `192.168.0.1:8080` to keep 4G CPE alive

3. **Campus Network Authentication** (`utils/school-net.go`)
   - `Login()`: Authenticates with carrier network (China Mobile) via HTTP GET to portal server
   - `Logout()`: Unbinds device from campus network portal

### Network Paths
| Path | Priority | Usage |
|------|----------|-------|
| WAN (campus) | Highest | Daytime primary, requires portal auth |
| WG tunnel (lab) | Medium | Nighttime transitional, ~48 min lifetime |
| 4G CPE | Lowest | Fallback via routing metrics, needs keepalive |

### Key Design Decisions
- `IsWGUp()` uses `ip link show wg` instead of `ifstatus wg` because WG may not be managed by netifd
- `IfAlive()` skips ARP probing when WG is up to avoid falsely detecting WAN failure and breaking the WG connection
- 4G CPE keepalive (TCP to 192.168.0.1:8080) runs every second even during WG mode, ensuring seamless fallback when WG tunnel drops after ~48 minutes

## Deployment Notes
- Designed to run on OpenWrt devices
- Required system commands: `ifstatus`, `ifup`, `arping`, `ip`, `/usr/bin/proxy`
- Hardcoded credentials in `main.go` (lines 15-18) need to be configured for deployment
- Campus network portal is at `10.1.99.100:801` (Wuxi University specific)
