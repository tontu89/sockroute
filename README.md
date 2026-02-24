# sockroute

Cross-platform TUN tunnel manager that routes specific IP addresses through SOCKS5 proxies using [tun2socks](https://github.com/xjasonlyu/tun2socks).

## Features

- Multiple concurrent TUN tunnels with independent SOCKS5 proxies
- Dynamic route management via IP list files with hot-reload
- Embedded tun2socks binaries (Linux) and wintun driver (Windows)
- System service support (install/uninstall/start/stop) via systemd and Windows Services
- Graceful shutdown with automatic route cleanup

## Requirements

- Go 1.25.7+
- Linux: root privileges (for TUN interface and route management)
- Windows: Administrator privileges (for TUN interface, routes, and wintun driver)

## Building

Use the build script to compile for Linux or Windows:

```bash
# Build for the current platform
./build/build.sh

# Build for Linux (amd64)
./build/build.sh linux

# Build for Windows (amd64)
./build/build.sh windows

# Build for both platforms
./build/build.sh all

# Set a custom version
VERSION=1.2.0 ./build/build.sh all
```

Output binaries are placed in the `dist/` directory.

## Configuration

Copy the example files and edit them for your environment:

```bash
cp config.example.toml config.toml
cp net1_ips.example.txt net1_ips.txt
cp net2_ips.example.txt net2_ips.txt
```

Edit `config.toml`:

```toml
[tunnels.net1]
proxy    = "socks5://127.0.0.1:1080"
gateway  = "10.0.0.1"
subnet   = "255.255.255.0"
ip_list  = "net1_ips.txt"

[tunnels.net2]
proxy    = "socks5://127.0.0.1:1081"
gateway  = "10.0.1.1"
subnet   = "255.255.255.0"
ip_list  = "net2_ips.txt"
```

### Tunnel Options

| Field    | Description                          | Default         |
|----------|--------------------------------------|-----------------|
| `proxy`  | SOCKS5 proxy URL                     | *(required)*    |
| `gateway`| Gateway IP for the TUN interface     | *(required)*    |
| `subnet` | Subnet mask                          | `255.255.255.0` |
| `ip_list`| Path to file containing IPs to route | *(required)*    |

### IP List Format

Plain text, one IP per line. Comments start with `#`:

```
# Web servers
192.0.2.10      # Server A
192.0.2.20      # Server B
```

## Usage

### Foreground Mode

```bash
# Use default config.toml in current directory
sudo ./sockroute

# Specify config file
sudo ./sockroute -config /etc/sockroute/config.toml

# Print version
./sockroute -version
```

### Service Mode

```bash
# Install as system service
sudo ./sockroute -service install

# Start the service
sudo ./sockroute -service start

# Stop the service
sudo ./sockroute -service stop

# Uninstall the service
sudo ./sockroute -service uninstall
```

## How It Works

1. Parses the TOML config and starts a tun2socks process per tunnel
2. Waits for each TUN interface to appear (up to 30 seconds)
3. Configures the interface IP and subnet
4. Loads routes from the IP list files
5. Watches IP list files for changes and reloads routes automatically
6. On shutdown (SIGINT/SIGTERM), removes all routes and stops tunnels

## Project Structure

```
sockroute/
├── cmd/sockroute/          # CLI entry point
├── internal/
│   ├── config/             # TOML configuration parser
│   ├── embedded/           # go:embed assets and extraction logic
│   │   └── assets/         # tun2socks binaries (linux/windows)
│   ├── route/              # Route management (netlink on Linux, netsh on Windows)
│   ├── service/            # System service wrapper (kardianos/service)
│   ├── tunnel/             # tun2socks subprocess management
│   └── watcher/            # File watcher with debouncing
├── build/                  # Build script
├── config.example.toml     # Example configuration
├── net1_ips.example.txt    # Example IP list
└── net2_ips.example.txt    # Example IP list
```

## License

All rights reserved.
