# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

NetSwitch is a network authentication daemon for OpenWrt devices that automatically handles campus network authentication for Wuxi University. It monitors the campus WAN, performs portal authentication, and auto-recovers from connection failures.

See README.md for full architecture and timing details.

## Common Commands

### Build
# Build for current architecture
go build -o netSwitch main.go

# Build for MIPS (OpenWrt typical architecture)
GOOS=linux GOARCH=mipsle GOMIPS=softfloat go build -o netSwitch main.go

### Run
# Run directly
go run main.go

# Run compiled binary
./netSwitch

## Architecture

### File Structure
- `main.go` — Main daemon: scheduling, time-based check logic, `tryConnect()` connection flow
- `utils/connection.go` — Connection utilities: `IsConnected()`, `IsWanUp()`, `IfAlive()` background monitor
- `utils/school-net.go` — Campus network portal authentication (Login/Logout)

### Core Functions

1. **Main Daemon** (`main.go`)
   - Schedules network checks based on time rules:
     - 0:00-6:19: No `work()` calls (nighttime campus network outage)
     - 6:20-6:59: Check every minute for network restoration
     - Other times: Check every 5 minutes
   - `tryConnect()` flow: WAN check → connectivity check → portal auth
   - `work()`: Wraps `tryConnect()` with up to 30 retries

2. **Connection Utilities** (`utils/connection.go`)
   - `IsConnected()`: Multi-target parallel TCP check (baidu.com, qq.com + IPs), 2+ successes = connected
   - `IsWanUp()`: Checks WAN interface via OpenWrt `ifstatus wan`, returns WanStatus with IPv4 and route info
   - `IfAlive()`: Background goroutine (every 1s): ARP ping WAN gateway, restart WAN (`ifup wan`) on 2 consecutive failures

3. **Campus Network Authentication** (`utils/school-net.go`)
   - `Login()`: Authenticates with carrier network (China Mobile) via HTTP GET to portal server
   - `Logout()`: Unbinds device from campus network portal (kept for future use, not currently called)

### Network Paths
| Path | Usage |
|------|-------|
| WAN (campus) | Primary, requires portal auth |

### Key Design Decisions
- `IsConnected()` requires multiple parallel TCP targets to reduce false positives
- `IfAlive()` uses ARP ping to monitor WAN health and auto-restarts the WAN interface after 2 consecutive failures

## Deployment Notes
- Designed to run on OpenWrt devices
- Required system commands: `ifstatus`, `ifup`, `arping`
- Hardcoded credentials in `main.go` need to be configured for deployment
- Campus network portal is at `10.1.99.100:801` (Wuxi University specific)
