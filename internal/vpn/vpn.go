package vpn

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/songgao/water"
)

// VPNMode defines the VPN operation mode
type VPNMode int

const (
	// TUNMode creates a TUN device for layer 3 routing
	TUNMode VPNMode = iota
	// TAPMode creates a TAP device for layer 2 bridging
	TAPMode
)

// VPNConfig holds VPN configuration
type VPNConfig struct {
	DeviceName string
	IPAddress  string
	Netmask    string
	MTU        int
	Mode       VPNMode
	Routes     []string // CIDR routes to route through VPN
	DNS        []string
}

// DefaultVPNConfig returns default VPN configuration
func DefaultVPNConfig() *VPNConfig {
	return &VPNConfig{
		DeviceName: "chainify0",
		IPAddress:  "10.0.0.1",
		Netmask:    "255.255.255.0",
		MTU:        1500,
		Mode:       TUNMode,
		Routes:     []string{"0.0.0.0/0"}, // Route all traffic
		DNS:        []string{"8.8.8.8", "8.8.4.4"},
	}
}

// VPNServer represents a VPN server that captures and routes traffic
type VPNServer struct {
	config      *VPNConfig
	iface       *water.Interface
	listener    net.Listener
	connections []net.Conn
	mu          sync.Mutex
	isRunning   bool
	ctx         context.Context
	cancel      context.CancelFunc
	upstream    string // upstream proxy address
	packetChan  chan []byte
}

// NewVPNServer creates a new VPN server
func NewVPNServer(config *VPNConfig) *VPNServer {
	if config == nil {
		config = DefaultVPNConfig()
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &VPNServer{
		config:     config,
		ctx:        ctx,
		cancel:     cancel,
		packetChan: make(chan []byte, 1000),
	}
}

// Start initializes and starts the VPN interface
func (v *VPNServer) Start(upstreamProxy string) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.isRunning {
		return fmt.Errorf("VPN server is already running")
	}

	v.upstream = upstreamProxy

	// Configure water interface
	ifconfig := water.Config{
		DeviceType: water.TUN,
	}

	if v.config.Mode == TAPMode {
		ifconfig.DeviceType = water.TAP
	}

	iface, err := water.New(ifconfig)
	if err != nil {
		return fmt.Errorf("failed to create TUN/TAP interface: %v", err)
	}
	v.iface = iface

	// Set interface name if supported
	if v.config.DeviceName != "" {
		if err := v.setInterfaceName(v.config.DeviceName); err != nil {
			fmt.Printf("Warning: could not set interface name: %v\n", err)
		}
	}

	// Configure IP address and bring up interface
	if err := v.configureInterface(); err != nil {
		iface.Close()
		return fmt.Errorf("failed to configure interface: %v", err)
	}

	// Set up routing
	if err := v.setupRoutes(); err != nil {
		iface.Close()
		return fmt.Errorf("failed to setup routes: %v", err)
	}

	v.isRunning = true

	// Start packet processing
	go v.processPackets()

	fmt.Printf("VPN server started on %s (%s/%s)\n", v.iface.Name(), v.config.IPAddress, v.config.Netmask)
	return nil
}

// setInterfaceName sets the interface name (platform-specific)
func (v *VPNServer) setInterfaceName(name string) error {
	switch runtime.GOOS {
	case "linux":
		cmd := exec.Command("ip", "link", "set", "dev", v.iface.Name(), "down")
		cmd.Run()
		cmd = exec.Command("ip", "link", "set", "dev", v.iface.Name(), "name", name)
		return cmd.Run()
	case "darwin":
		// macOS requires renaming via ifconfig
		cmd := exec.Command("ifconfig", v.iface.Name(), "down")
		cmd.Run()
		// Note: macOS TUN interfaces have fixed names, may need workaround
		return nil
	case "windows":
		// Windows interface naming is handled differently
		return nil
	}
	return nil
}

// configureInterface configures the IP address and brings up the interface
func (v *VPNServer) configureInterface() error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		// Set IP address
		cmd = exec.Command("ip", "addr", "add", 
			fmt.Sprintf("%s/%s", v.config.IPAddress, maskToCIDR(v.config.Netmask)), 
			"dev", v.iface.Name())
		if err := cmd.Run(); err != nil {
			return err
		}
		// Bring up interface
		cmd = exec.Command("ip", "link", "set", "dev", v.iface.Name(), "up")
		return cmd.Run()

	case "darwin":
		cmd = exec.Command("ifconfig", v.iface.Name(), 
			v.config.IPAddress, v.config.IPAddress, 
			"netmask", v.config.Netmask, "up")
		return cmd.Run()

	case "windows":
		// Use netsh for Windows
		cmd = exec.Command("netsh", "interface", "ip", "set", "address",
			fmt.Sprintf("name=%s", v.iface.Name()),
			"static", v.config.IPAddress, v.config.Netmask)
		return cmd.Run()
	}

	return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
}

// setupRoutes sets up routing rules to direct traffic through VPN
func (v *VPNServer) setupRoutes() error {
	for _, route := range v.config.Routes {
		var cmd *exec.Cmd

		switch runtime.GOOS {
		case "linux":
			cmd = exec.Command("ip", "route", "add", route, "dev", v.iface.Name())
		case "darwin":
			cmd = exec.Command("route", "-n", "add", "-net", route, "-interface", v.iface.Name())
		case "windows":
			cmd = exec.Command("route", "ADD", route, "MASK", cidrToMask(route), v.config.IPAddress)
		default:
			return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
		}

		if err := cmd.Run(); err != nil {
			fmt.Printf("Warning: failed to add route %s: %v\n", route, err)
			// Continue with other routes
		}
	}

	// Setup DNS if configured
	if len(v.config.DNS) > 0 {
		if err := v.setupDNS(); err != nil {
			fmt.Printf("Warning: failed to setup DNS: %v\n", err)
		}
	}

	return nil
}

// setupDNS configures DNS settings
func (v *VPNServer) setupDNS() error {
	switch runtime.GOOS {
	case "linux":
		// Create resolv.conf entry (requires root)
		content := fmt.Sprintf("nameserver %s\n", v.config.DNS[0])
		if len(v.config.DNS) > 1 {
			content += fmt.Sprintf("nameserver %s\n", v.config.DNS[1])
		}
		return os.WriteFile("/etc/resolv.conf.chainify", []byte(content), 0644)
	case "darwin":
		// macOS DNS configuration via scutil - simplified
		// In production would use proper macOS DNS API
		return nil
	case "windows":
		// Windows DNS via netsh
		for i, dns := range v.config.DNS {
			index := "1"
			if i > 0 {
				index = "2"
			}
			cmd := exec.Command("netsh", "interface", "ip", "set", "dns",
				fmt.Sprintf("name=%s", v.iface.Name()), "static", dns, index)
			_ = cmd.Run()
		}
		return nil
	}
	return nil
}

// processPackets reads packets from the TUN/TAP interface and forwards them
func (v *VPNServer) processPackets() {
	buffer := make([]byte, v.config.MTU)

	for {
		select {
		case <-v.ctx.Done():
			return
		default:
			n, err := v.iface.Read(buffer)
			if err != nil {
				if v.ctx.Err() != nil {
					return
				}
				fmt.Printf("Error reading packet: %v\n", err)
				time.Sleep(100 * time.Millisecond)
				continue
			}

			if n == 0 {
				continue
			}

			packet := make([]byte, n)
			copy(packet, buffer[:n])

			// Process packet based on mode
			if v.config.Mode == TUNMode {
				v.handleTUNPacket(packet)
			} else {
				v.handleTAPPacket(packet)
			}
		}
	}
}

// handleTUNPacket processes Layer 3 IP packets
func (v *VPNServer) handleTUNPacket(packet []byte) {
	if len(packet) < 20 {
		return
	}

	// Extract IP header info
	version := (packet[0] >> 4) & 0x0F
	if version != 4 && version != 6 {
		return
	}

	var dstIP net.IP
	if version == 4 {
		dstIP = packet[16:20]
	} else {
		dstIP = packet[24:40]
	}

	// Forward packet through upstream proxy if configured
	if v.upstream != "" {
		v.forwardThroughProxy(packet, dstIP)
	}
}

// handleTAPPacket processes Layer 2 Ethernet frames
func (v *VPNServer) handleTAPPacket(packet []byte) {
	if len(packet) < 14 {
		return
	}

	// Ethernet frame - extract destination MAC
	// For now, forward all broadcast/multicast and known unicast
	v.forwardThroughProxy(packet, nil)
}

// forwardThroughProxy forwards packets through the upstream proxy
func (v *VPNServer) forwardThroughProxy(packet []byte, dstIP net.IP) {
	// In a full implementation, this would:
	// 1. Parse the packet to extract TCP/UDP payload
	// 2. Establish connection through upstream proxy
	// 3. Forward the payload
	
	// Simplified: just track statistics
	select {
	case v.packetChan <- packet:
	default:
		// Drop packet if channel is full
	}
}

// Stop shuts down the VPN server
func (v *VPNServer) Stop() error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if !v.isRunning {
		return nil
	}

	v.cancel()

	// Cleanup routes
	v.cleanupRoutes()

	// Close interface
	if v.iface != nil {
		if err := v.iface.Close(); err != nil {
			return err
		}
	}

	v.isRunning = false
	fmt.Println("VPN server stopped")
	return nil
}

// cleanupRoutes removes routing rules
func (v *VPNServer) cleanupRoutes() {
	for _, route := range v.config.Routes {
		var cmd *exec.Cmd

		switch runtime.GOOS {
		case "linux":
			cmd = exec.Command("ip", "route", "del", route, "dev", v.iface.Name())
		case "darwin":
			cmd = exec.Command("route", "-n", "delete", "-net", route, "-interface", v.iface.Name())
		case "windows":
			cmd = exec.Command("route", "DELETE", route)
		}

		if cmd != nil {
			_ = cmd.Run()
		}
	}
}

// IsRunning returns whether the VPN server is running
func (v *VPNServer) IsRunning() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.isRunning
}

// GetStats returns VPN statistics
func (v *VPNServer) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"running":       v.isRunning,
		"device":        v.iface.Name(),
		"ip":            v.config.IPAddress,
		"packets_queued": len(v.packetChan),
		"upstream":      v.upstream,
	}
}

// Helper functions

// maskToCIDR converts netmask to CIDR notation
func maskToCIDR(mask string) string {
	ip := net.ParseIP(mask)
	if ip == nil {
		return "24"
	}
	
	bits := 0
	for _, b := range ip.To4() {
		for b != 0 {
			bits += int(b & 1)
			b >>= 1
		}
	}
	return fmt.Sprintf("%d", bits)
}

// cidrToMask extracts netmask from CIDR notation
func cidrToMask(cidr string) string {
	_, ipnet, err := net.ParseCIDR("0.0.0.0/" + cidr[len(cidr)-2:])
	if err != nil {
		return "255.255.255.0"
	}
	mask := ipnet.Mask
	return fmt.Sprintf("%d.%d.%d.%d", mask[0], mask[1], mask[2], mask[3])
}
