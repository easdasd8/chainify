# ROADMAP

This document outlines the development roadmap for Chainify.

## Current Status: Alpha/Beta

Chainify is currently in **Alpha/Beta** stage. Core functionality is working, but some features require additional development.

---

## 🐛 Bugs & Refactoring (Priority)

### High Priority
- [ ] **VPN Mode Packet Routing**: Complete the packet forwarding logic through upstream proxy in `internal/vpn/vpn.go`
  - Currently TUN/TAP interface creation works
  - Missing: TCP/UDP payload extraction and proxy tunneling
  
- [ ] **Proxy Mode CONNECT Support**: Implement full HTTP CONNECT method handling
  - Basic HTTP proxying works via `StandaloneServer`
  - HTTPS tunneling needs completion

- [ ] **VLESS/VMess/Reality/Trojan**: Integrate proper protocol libraries
  - Current implementations are placeholders
  - Need external dependencies for full protocol support

### Medium Priority
- [ ] **Error Handling Improvements**: Add structured error types and better error messages
- [ ] **Logging System**: Implement configurable logging (currently uses `fmt.Printf`)
  - Support for log levels (debug, info, warn, error)
  - File rotation and size limits
  
- [ ] **Memory Leaks**: Review goroutine cleanup in health checker and chain manager
- [ ] **Context Propagation**: Ensure all network operations respect context cancellation

### Low Priority
- [ ] **Code Documentation**: Add GoDoc comments to all exported functions
- [ ] **Unit Tests**: Increase test coverage (currently minimal)
- [ ] **Configuration Validation**: Add schema validation for config.json

---

## ✨ New Features

### Phase 1 (Next Release)
- [ ] **Traffic Statistics**: Monitor bytes sent/received per chain
- [ ] **Advanced Logging**: Configurable log levels and file output
- [ ] **GUI Completion**: Finish frontend implementation for all backend features
- [ ] **System Tray Integration**: Minimize to tray with quick controls

### Phase 2 (Future)
- [ ] **Proxy Import/Export**: Support standard formats
  - sing-box configuration
  - Clash configuration
  - Subscription URLs
  
- [ ] **Rule-Based Routing**: Route specific domains/IPs through different chains
- [ ] **Load Balancing**: Distribute traffic across multiple chains
- [ ] **API Server**: REST API for remote management

### Phase 3 (Long-term)
- [ ] **Plugin System**: Extensible architecture for custom protocols
- [ ] **Cloud Sync**: Synchronize configurations across devices
- [ ] **Mobile Apps**: iOS/Android clients
- [ ] **Built-in Proxy Protocols**: Native implementations of VLESS, VMess, Trojan

---

## 🔒 Security Considerations

### Current Security Measures
- Configuration files stored locally (no cloud sync by default)
- Tor integration uses official Tor daemon
- No hardcoded secrets in codebase

### Planned Security Improvements
- [ ] **Encrypted Configuration**: Optional encryption for sensitive data (passwords, UUIDs)
- [ ] **Certificate Pinning**: For HTTPS proxy connections
- [ ] **Audit Mode**: Log all proxy decisions for security auditing
- [ ] **Sandbox Mode**: Restrict application permissions where possible

---

## 📋 Version History

### v1.0.0 (Current)
- ✅ Core proxy chain management
- ✅ Automatic failover and bypass
- ✅ Health checking system
- ✅ Tor integration
- ✅ System proxy mode (Windows/macOS/Linux)
- ⚠️ VPN mode (partial)
- ⚠️ Proxy mode (partial)
- ⚠️ Advanced protocols (placeholder)

### Planned: v1.1.0
- Complete VPN mode implementation
- Full Proxy mode with CONNECT support
- Traffic statistics dashboard
- Improved logging

### Planned: v2.0.0
- Rule-based routing
- Load balancing
- Import/export functionality
- Mobile applications

---

## 🤝 Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on how to contribute to Chainify.

### Areas Needing Contribution
1. **Protocol Implementations**: Experts in VLESS, VMess, Reality, Trojan protocols
2. **Frontend Development**: Wails/JavaScript developers for GUI improvements
3. **Testing**: Help with unit tests and integration tests
4. **Documentation**: Translations and examples
5. **Security Audit**: Security researchers to review code

---

## 📞 Contact & Support

- **Issues**: GitHub Issues for bug reports and feature requests
- **Discussions**: GitHub Discussions for questions and ideas
- **Security**: Report vulnerabilities via SECURITY.md process
