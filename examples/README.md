# Chainify Examples

This directory contains example configuration files for Chainify.

## Files

### `basic-config.json`
A basic configuration with:
- Two proxy nodes (SOCKS5 and HTTP)
- One simple two-hop chain
- Default health check settings

**Use case:** Getting started with Chainify, testing basic proxy chaining.

### `tor-chain-config.json`
Configuration for Tor integration:
- Tor node using local SOCKS port 9050
- Exit node (SOCKS5) after Tor
- Tor daemon enabled in global config

**Use case:** Anonymous browsing through Tor followed by an exit proxy.

### `advanced-multi-chain.json` (Planned)
Multiple chains with different protocols for various use cases.

## How to Use

1. Copy an example config to your project root:
   ```bash
   cp examples/basic-config.json config.json
   ```

2. Edit the configuration with your actual proxy details:
   - Replace `host` and `port` with real server addresses
   - Update `username` and `password` with your credentials
   - Modify chain `node_ids` to match your desired routing

3. Start Chainify:
   ```bash
   wails dev
   # or
   ./chainify
   ```

## Configuration Notes

### Node IDs
- Each node must have a unique `id`
- Chain `node_ids` must reference existing node IDs
- Disabled nodes (`"enabled": false`) are skipped in chains

### Protocol Support
- ✅ Fully working: `socks4`, `socks5`, `http`, `https`, `tor`
- ⚠️ Partial implementation: `vless`, `vmess`, `reality`, `trojan`

### Health Check
The health checker runs every `interval_secs` seconds and:
- Tests connectivity through each node
- Tracks latency and success rate
- Can auto-bypass failed nodes if `bypass_on_failure: true`

### Tor Integration
When using Tor:
1. Set `tor_config.enabled: true`
2. Ensure Tor is installed on your system
3. The Tor node uses the SOCKS port (default 9050)
4. Use "New Identity" feature to rotate circuits
