# Chainify - Proxy Manager

> **Status:** Alpha/Beta — некоторые функции находятся в разработке

A comprehensive proxy manager application written in Go that supports multiple protocols including Tor, SOCKS4, SOCKS5, HTTP, HTTPS, VLESS, VMess, Reality, Trojan, and others. Built with Wails framework for a modern GUI experience.

## Features

### ✅ Fully Implemented
- **Multiple Protocol Support**: Tor, SOCKS4, SOCKS5, HTTP, HTTPS
- **Proxy Chain Management**: Create chains where requests pass through multiple proxies sequentially
- **Automatic Failover**: If any proxy in the chain becomes unreachable, the system automatically bypasses it
- **Health Checking**: Continuous or periodic testing of proxies for connectivity and reliability
- **Tor Integration**: Seamlessly incorporate Tor nodes into proxy chains with identity rotation
- **System Proxy Mode**: Set Chainify as your system-wide proxy on Windows, macOS, and Linux
- **Flexible Configuration**: JSON-based configuration for nodes, chains, and global settings

### ⚠️ Partially Implemented / In Development
- **VLESS, VMess, Reality, Trojan**: Protocol structures exist but full connection logic requires additional libraries
- **VPN Mode (Full Tunnel)**: TUN/TAP interface creation works, but packet routing through upstream proxy needs completion
- **Proxy Mode (Standalone Server)**: Basic HTTP proxy server implemented, full CONNECT method support in progress

### 🔜 Planned
- Advanced logging with configurable levels
- Traffic statistics and monitoring
- Proxy import/export from standard formats (sing-box, Clash)

## Project Structure

```
chainify/
├── main.go                 # Application entry point and Wails setup
├── go.mod                  # Go module definition
├── config.json             # Configuration file (generated on first run)
├── internal/
│   ├── config/
│   │   └── config.go       # Configuration management (Node, ChainConfig, GlobalConfig)
│   ├── proxy/
│   │   └── proxy.go        # Proxy protocol implementations (HTTP, SOCKS4/5, VLESS, VMess, Trojan, Reality)
│   ├── chain/
│   │   └── chain.go        # Proxy chain logic with automatic failover and bypass
│   ├── healthcheck/
│   │   └── healthcheck.go  # Health checking system with latency monitoring
│   ├── tor/
│   │   └── tor.go          # Tor daemon integration (start/stop, new identity, circuit info)
│   ├── vpn/
│   │   └── vpn.go          # VPN mode implementation (TUN/TAP interface, routing) [In Development]
│   └── systemproxy/
│   │   ├── systemproxy.go  # System proxy manager (cross-platform: Windows/macOS/Linux)
│   │   └── system_proxy.go # Additional system proxy utilities
├── frontend/
│   ├── app/
│   │   └── index.html      # Main HTML template
│   ├── css/
│   │   └── app.css         # Dark green theme styles
│   └── js/
│       └── app.js          # Frontend JavaScript logic
└── cmd/
    └── app.go              # App struct with backend methods (Wails bindings)
```

## Installation

### Prerequisites

- Go 1.19 or higher
- Node.js and npm (for Wails frontend)
- Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- Tor (optional, for Tor integration)

### Building from Source

```bash
# Clone the repository
cd chainify

# Install dependencies
go mod tidy

# Build the application
wails build

# Or for development mode
wails dev
```

### Binary Release

Pre-built binaries are available in the `build/bin` directory after running `wails build`.

## Configuration

### Configuration File (config.json)

The configuration file is automatically created on first run. You can edit it to customize settings:

```json
{
  "global": {
    "operation_mode": "direct",
    "system_proxy": {
      "host": "127.0.0.1",
      "port": 8080
    },
    "health_check": {
      "enabled": true,
      "interval_secs": 60,
      "timeout_secs": 10,
      "max_retries": 3,
      "auto_remove_bad": false,
      "bypass_on_failure": true
    },
    "tor_config": {
      "enabled": false,
      "data_dir": "./tor_data",
      "control_port": 9051,
      "socks_port": 9050,
      "use_bridges": false,
      "country_code": ""
    },
    "logging": {
      "level": "info",
      "format": "json",
      "file": "chainify.log"
    }
  },
  "nodes": [],
  "chains": [],
  "version": "1.0.0"
}
```

### Configuration Fields Reference

#### Global Settings (`global` object)
| Field | Type | Description | Default |
|-------|------|-------------|---------|
| `operation_mode` | string | Operation mode: `direct`, `system`, `vpn` | `"direct"` |
| `system_proxy.host` | string | Listen address for proxy mode | `"127.0.0.1"` |
| `system_proxy.port` | int | Listen port for proxy mode | `8080` |
| `health_check.enabled` | bool | Enable periodic health checks | `true` |
| `health_check.interval_secs` | int | Check interval in seconds | `60` |
| `health_check.timeout_secs` | int | Connection timeout | `10` |
| `health_check.max_retries` | int | Max retries before marking unhealthy | `3` |
| `health_check.bypass_on_failure` | bool | Auto-bypass failed nodes in chain | `true` |
| `tor_config.data_dir` | string | Tor data directory | `"./tor_data"` |
| `tor_config.control_port` | int | Tor control port | `9051` |
| `tor_config.socks_port` | int | Tor SOCKS port | `9050` |
| `tor_config.use_bridges` | bool | Use Tor bridges | `false` |
| `tor_config.country_code` | string | Exit node country code (e.g., "US") | `""` |

#### Node Configuration (`nodes` array)
Each node requires:
- `id` (string): Unique identifier (UUID recommended)
- `name` (string): Display name
- `protocol` (string): One of: `tor`, `socks4`, `socks5`, `http`, `https`, `vless`, `vmess`, `reality`, `trojan`
- `host` (string): Server hostname or IP
- `port` (int): Server port
- `enabled` (bool): Whether the node is active

Optional fields depending on protocol:
- `username` (string): For HTTP/SOCKS5 authentication
- `password` (string): For HTTP/SOCKS5/Trojan authentication
- `uuid` (string): For VLESS/VMess protocols
- `path` (string): For Reality/VMess path configuration
- `sni` (string): Server Name Indication for TLS

#### Chain Configuration (`chains` array)
- `id` (string): Unique chain identifier
- `name` (string): Display name
- `node_ids` (array): Ordered list of node IDs to traverse
- `enabled` (bool): Whether the chain is active

### Adding Proxy Nodes

You can add nodes via the GUI or by editing the configuration file. Each node requires:

- `id`: Unique identifier (UUID recommended)
- `name`: Display name
- `protocol`: One of: tor, socks4, socks5, http, https, vless, vmess, reality, trojan
- `host`: Server hostname or IP
- `port`: Server port
- `enabled`: Whether the node is active
- Optional fields: `username`, `password`, `uuid`, `path`, `sni`

Example node configurations:

```json
{
  "nodes": [
    {
      "id": "socks5-proxy-1",
      "name": "My SOCKS5 Proxy",
      "protocol": "socks5",
      "host": "proxy.example.com",
      "port": 1080,
      "username": "user",
      "password": "pass",
      "enabled": true
    },
    {
      "id": "vless-proxy-1",
      "name": "VLESS Server",
      "protocol": "vless",
      "host": "vless.example.com",
      "port": 443,
      "uuid": "your-uuid-here",
      "sni": "example.com",
      "enabled": true
    },
    {
      "id": "trojan-proxy-1",
      "name": "Trojan Server",
      "protocol": "trojan",
      "host": "trojan.example.com",
      "port": 443,
      "password": "your-password",
      "sni": "example.com",
      "enabled": true
    }
  ]
}
```

### Creating Proxy Chains

Chains define the order of proxies that traffic will pass through:

```json
{
  "chains": [
    {
      "id": "chain-1",
      "name": "Tor → SOCKS5 Chain",
      "node_ids": ["tor-auto", "socks5-proxy-1"],
      "enabled": true
    },
    {
      "id": "chain-2",
      "name": "Triple Hop Chain",
      "node_ids": ["socks5-proxy-1", "http-proxy-1", "trojan-proxy-1"],
      "enabled": true
    }
  ]
}
```

## Usage

### Starting the Application

```bash
# Run in development mode
wails dev

# Run compiled binary
./chainify
```

### GUI Overview

1. **Dashboard**: View active chains, health summary, quick stats, and chain visualization
2. **Proxy Nodes**: Add, edit, enable/disable, and delete proxy nodes
3. **Proxy Chains**: Create and manage proxy chains
4. **Tor Network**: Start/stop Tor, request new identities, view circuit info
5. **Settings**: Configure operation mode, health check settings, and Tor options

### Operation Modes

Chainify supports multiple operation modes to suit different use cases:

1. **Direct Mode**: No proxy routing - traffic goes directly to destinations
   
2. **System Proxy Mode**: 
   - Chainify sets itself as the system-wide proxy
   - All applications respecting system proxy settings will route through Chainify
   - Works on Windows, macOS, and Linux
   - Configure in Settings → Operation Mode → System Proxy
   - Click "Enable System Proxy" button to activate

3. **VPN Mode** (Full Tunnel):
   - Creates a virtual network interface (TUN/TAP)
   - ALL traffic is routed through the VPN interface
   - Bypasses application-level proxy settings
   - Requires administrator/root privileges
   - Configure upstream chain for VPN traffic
   - Click "Start VPN Mode" to enable

4. **Proxy Mode** (Standalone Server):
   - Chainify acts as a local proxy server
   - Other applications can configure Chainify as their manual proxy
   - Does not modify system settings
   - Default listen address: 127.0.0.1:8080
   - Click "Start Proxy Mode" to enable

### Using Individual Proxies

You can use any single proxy node independently without creating chains:

1. Go to "Proxy Nodes" tab
2. Find the proxy you want to use
3. Click "Use Individually" button
4. The proxy will start listening on a dedicated port
5. Configure your application to use `127.0.0.1:<port>`

This is useful for:
- Testing individual proxies
- Using specific proxies for specific applications
- Quick proxy switching without chain management

### Health Check System

The health checker continuously monitors proxy availability:

- Runs at configurable intervals (default: 60 seconds)
- Tests connectivity to each node
- Marks unhealthy nodes and optionally bypasses them
- Updates success rate metrics

### Tor Integration

Chainify includes built-in Tor support:

1. Ensure Tor is installed on your system
2. Navigate to the Tor Network tab
3. Click "Start Tor" to launch the Tor daemon
4. Add Tor as a node in your proxy chains
5. Use "New Identity" to request a new circuit

## API Reference

### Backend Methods (Go)

#### Configuration Methods
| Method | Description |
|--------|-------------|
| `GetConfig()` | Returns current configuration |
| `GetNodes()` | Returns all configured nodes |
| `GetChains()` | Returns all configured chains |
| `AddNode(node)` | Adds a new proxy node |
| `RemoveNode(id)` | Removes a proxy node |
| `UpdateNode(node)` | Updates an existing node |
| `ToggleNodeEnabled(id)` | Toggles node enabled state |
| `AddChain(chain)` | Adds a new proxy chain |
| `RemoveChain(id)` | Removes a proxy chain |
| `GetChainStatus(id)` | Gets detailed chain status |
| `GetAllChainStatuses()` | Gets status of all chains |
| `SaveConfig()` | Saves configuration |
| `ReloadConfig()` | Reloads configuration |

#### Operation Mode Methods
| Method | Description |
|--------|-------------|
| `SetOperationMode(mode)` | Sets operation mode (direct/system/vpn) |
| `GetOperationMode()` | Gets current operation mode |
| `GetActiveModes()` | Gets all active modes status |

#### System Proxy Methods
| Method | Description |
|--------|-------------|
| `EnableSystemProxy()` | Enables system-wide proxy |
| `DisableSystemProxy()` | Disables system-wide proxy |
| `GetSystemProxyStatus()` | Gets system proxy status |
| `UpdateSystemProxyConfig(host, port, useHTTPS, bypassList)` | Updates system proxy config |

#### VPN Mode Methods
| Method | Description |
|--------|-------------|
| `StartVPNMode(chainID)` | Starts VPN mode with specified chain |
| `StopVPNMode()` | Stops VPN mode |
| `GetVPNStatus()` | Gets VPN status and statistics |
| `UpdateVPNConfig(deviceName, ipAddress, netmask, routes, dns)` | Updates VPN config |

#### Proxy Mode Methods
| Method | Description |
|--------|-------------|
| `StartProxyMode(chainID)` | Starts standalone proxy server |
| `StopProxyMode()` | Stops standalone proxy server |
| `GetProxyModeStatus()` | Gets proxy mode status |

#### Individual Proxy Methods
| Method | Description |
|--------|-------------|
| `UseNodeAsProxy(nodeID)` | Uses single node as standalone proxy |
| `StopUsingNode(nodeID)` | Stops using node as standalone proxy |

#### Tor Methods
| Method | Description |
|--------|-------------|
| `StartTor()` | Starts Tor daemon |
| `StopTor()` | Stops Tor daemon |
| `GetTorStatus()` | Gets Tor status |
| `NewIdentity()` | Requests new Tor identity |
| `IsTorInstalled()` | Checks if Tor is installed |
| `GetTorVersion()` | Gets Tor version |

#### Health Check Methods
| Method | Description |
|--------|-------------|
| `RunHealthCheck()` | Runs immediate health check |
| `GetHealthSummary()` | Gets health summary for all chains |

## Troubleshooting

### Common Issues

1. **Tor not starting**: Ensure Tor is installed and accessible in PATH
2. **Connection failures**: Check firewall settings and proxy credentials
3. **GUI not loading**: Verify frontend assets are embedded correctly

### Logs

Application logs are written to `chainify.log` (configurable in config.json).

## License

MIT License - See LICENSE file for details.

## Contributing

Contributions are welcome! Please submit pull requests or open issues for bugs and feature requests.
