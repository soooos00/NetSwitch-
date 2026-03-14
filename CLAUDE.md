# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview
NetSwitch is a network management daemon for OpenWrt devices that automatically handles campus network authentication and network switching for Wuxi University campus networks. It automatically switches between campus carrier network and laboratory network based on time schedules and connectivity status.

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

### Core Components

1. **Main Daemon** (`main.go`)
   - Schedules network checks based on time rules
   - Handles graceful shutdown via OS signals
   - Runs connectivity checks on defined intervals
   - Time-based network switching logic:
     - 1:00-6:20: Maintenance window, no connection attempts
     - 6:20-6:59: Check every minute for network restoration
     - 23:00 & 23:30: High-frequency checks for network cutover
     - Other times: Check every 5 minutes

2. **Connection Utilities** (`utils/connection.go`)
   - `IsConnected()`: Verifies internet connectivity via baidu.com:443
   - `IsWanUp()`: Checks WAN interface status using OpenWrt `ifstatus` command
   - `EnableLabNet()`: Toggles laboratory network proxy using `/usr/bin/proxy`
   - `IfAlive()`: Background goroutine that monitors WAN interface health via ARP ping and automatically restarts WAN interface if it fails

3. **Campus Network Authentication** (`utils/school-net.go`)
   - Implements Wuxi University campus network portal authentication
   - `Login()`: Authenticates with carrier network (China Mobile) using HTTP GET request to portal server
   - `Logout()`: Unbinds device from campus network portal

## Deployment Notes
- Designed to run on OpenWrt devices
- Requires system commands: `ifstatus`, `arping`, `ifup`, `/usr/bin/proxy`
- Hardcoded credentials in `main.go` (lines 15-18) need to be configured for deployment
- Campus network portal is at `10.1.99.100:801` (Wuxi University specific)

## Important Behaviors
- After 23:00: Automatically logs out of campus network and switches to laboratory network
- Before 23:00: Uses campus carrier network with automatic re-authentication
- 5 retry attempts per connection check
- ARP ping monitoring runs continuously in background to detect WAN interface failures
