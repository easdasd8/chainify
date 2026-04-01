package tor

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"chainify/internal/config"
)

// TorManager handles Tor daemon lifecycle and configuration
type TorManager struct {
	config     config.GlobalConfig
	cmd        *exec.Cmd
	controlConn net.Conn
	socksPort  int
	controlPort int
	dataDir    string
	running    bool
	mu         sync.RWMutex
	statusChan chan TorStatus
}

// TorStatus represents the current status of Tor
type TorStatus struct {
	State       string // starting, running, stopped, error
	Message     string
	SOCKSPort   int
	CircuitID   string
	ExitCountry string
	Uptime      time.Duration
}

// NewTorManager creates a new Tor manager
func NewTorManager(cfg config.GlobalConfig) *TorManager {
	return &TorManager{
		config:     cfg,
		socksPort:  cfg.TorConfig.SOCKSPort,
		controlPort: cfg.TorConfig.ControlPort,
		dataDir:    cfg.TorConfig.DataDir,
		statusChan: make(chan TorStatus, 10),
	}
}

// Start starts the Tor daemon
func (tm *TorManager) Start(ctx context.Context) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tm.running {
		return fmt.Errorf("tor is already running")
	}

	// Create data directory
	if err := os.MkdirAll(tm.dataDir, 0700); err != nil {
		return fmt.Errorf("failed to create tor data dir: %w", err)
	}

	// Generate torrc configuration
	torrcPath := filepath.Join(tm.dataDir, "torrc")
	if err := tm.generateTorrc(torrcPath); err != nil {
		return fmt.Errorf("failed to generate torrc: %w", err)
	}

	// Find tor executable
	torPath, err := exec.LookPath("tor")
	if err != nil {
		// Try common locations
		possiblePaths := []string{
			"/usr/bin/tor",
			"/usr/local/bin/tor",
			"/opt/tor/bin/tor",
		}
		found := false
		for _, p := range possiblePaths {
			if _, err := os.Stat(p); err == nil {
				torPath = p
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("tor executable not found - please install tor")
		}
	}

	// Start tor process
	tm.cmd = exec.CommandContext(ctx, torPath, "-f", torrcPath)
	tm.cmd.Stdout = os.Stdout
	tm.cmd.Stderr = os.Stderr

	if err := tm.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start tor: %w", err)
	}

	tm.running = true

	// Wait for tor to be ready
	go tm.waitForReady(ctx)

	return nil
}

// generateTorrc generates the torrc configuration file
func (tm *TorManager) generateTorrc(path string) error {
	var sb strings.Builder

	sb.WriteString("# Chainify generated torrc\n")
	sb.WriteString(fmt.Sprintf("SOCKSPort %d\n", tm.socksPort))
	sb.WriteString(fmt.Sprintf("ControlPort %d\n", tm.controlPort))
	sb.WriteString(fmt.Sprintf("DataDirectory %s\n", tm.dataDir))
	sb.WriteString("CookieAuthentication 1\n")
	sb.WriteString("__LeaveCachesUnprotected 1\n")

	// Add bridges if configured
	if tm.config.TorConfig.UseBridges {
		sb.WriteString("UseBridges 1\n")
		// Add bridge lines here if specific bridges are configured
	}

	// Add country restriction if configured
	if tm.config.TorConfig.CountryCode != "" {
		sb.WriteString(fmt.Sprintf("ExitNodes {%s}\n", tm.config.TorConfig.CountryCode))
		sb.WriteString(fmt.Sprintf("StrictNodes 1\n"))
	}

	return os.WriteFile(path, []byte(sb.String()), 0600)
}

// waitForReady waits for Tor to become ready
func (tm *TorManager) waitForReady(ctx context.Context) {
	maxAttempts := 30
	for i := 0; i < maxAttempts; i++ {
		select {
		case <-ctx.Done():
			return
		default:
			conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", tm.socksPort), 2*time.Second)
			if err == nil {
				conn.Close()
				tm.statusChan <- TorStatus{
					State:     "running",
					Message:   "Tor is ready",
					SOCKSPort: tm.socksPort,
				}
				return
			}
			time.Sleep(time.Second)
		}
	}

	tm.statusChan <- TorStatus{
		State:   "error",
		Message: "Tor failed to start within timeout",
	}
}

// Stop stops the Tor daemon
func (tm *TorManager) Stop() error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if !tm.running {
		return nil
	}

	// Close control connection
	if tm.controlConn != nil {
		tm.controlConn.Close()
	}

	// Stop the process
	if tm.cmd != nil && tm.cmd.Process != nil {
		tm.cmd.Process.Kill()
	}

	tm.running = false
	tm.statusChan <- TorStatus{
		State:   "stopped",
		Message: "Tor stopped",
	}

	return nil
}

// ConnectControl connects to the Tor control port
func (tm *TorManager) ConnectControl() error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", tm.controlPort), 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to control port: %w", err)
	}

	tm.controlConn = conn
	return nil
}

// Authenticate authenticates with the Tor control port
func (tm *TorManager) Authenticate() error {
	if tm.controlConn == nil {
		return fmt.Errorf("not connected to control port")
	}

	// Send PROTOCOLINFO command
	_, err := tm.controlConn.Write([]byte("PROTOCOLINFO 1\r\n"))
	if err != nil {
		return err
	}

	// Read response
	reader := bufio.NewReader(tm.controlConn)
	line, err := reader.ReadString('\n')
	if err != nil {
		return err
	}

	if !strings.HasPrefix(line, "250-") {
		return fmt.Errorf("authentication failed: %s", line)
	}

	return nil
}

// GetCircuitInfo returns information about current circuits
func (tm *TorManager) GetCircuitInfo() ([]CircuitInfo, error) {
	if tm.controlConn == nil {
		return nil, fmt.Errorf("not connected to control port")
	}

	// Send GETINFO command
	_, err := tm.controlConn.Write([]byte("GETINFO circuit-status\r\n"))
	if err != nil {
		return nil, err
	}

	reader := bufio.NewReader(tm.controlConn)
	var circuits []CircuitInfo

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}

		line = strings.TrimSpace(line)
		if line == "." || line == "" {
			break
		}

		if strings.HasPrefix(line, "250-") || strings.HasPrefix(line, "250 ") {
			parts := strings.SplitN(line[4:], " ", 3)
			if len(parts) >= 2 {
				circuit := CircuitInfo{
					ID:    parts[0],
					State: parts[1],
				}
				if len(parts) >= 3 {
					circuit.Path = parts[2]
				}
				circuits = append(circuits, circuit)
			}
		}
	}

	return circuits, nil
}

// CircuitInfo contains information about a Tor circuit
type CircuitInfo struct {
	ID    string
	State string
	Path  string
}

// Signal sends a signal to Tor (e.g., NEWNYM for new identity)
func (tm *TorManager) Signal(signal string) error {
	if tm.controlConn == nil {
		return fmt.Errorf("not connected to control port")
	}

	_, err := fmt.Fprintf(tm.controlConn, "SIGNAL %s\r\n", signal)
	return err
}

// NewIdentity requests a new Tor identity (new circuit)
func (tm *TorManager) NewIdentity() error {
	return tm.Signal("NEWNYM")
}

// GetStatus returns the current Tor status
func (tm *TorManager) GetStatus() TorStatus {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	if !tm.running {
		return TorStatus{
			State:   "stopped",
			Message: "Tor is not running",
		}
	}

	return TorStatus{
		State:     "running",
		Message:   "Tor is running",
		SOCKSPort: tm.socksPort,
	}
}

// IsRunning returns whether Tor is currently running
func (tm *TorManager) IsRunning() bool {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.running
}

// GetSOCKSPort returns the SOCKS port number
func (tm *TorManager) GetSOCKSPort() int {
	return tm.socksPort
}

// StatusChannel returns the status channel for monitoring
func (tm *TorManager) StatusChannel() <-chan TorStatus {
	return tm.statusChan
}

// CreateTorNode creates a config.Node for Tor proxy
func CreateTorNode(tm *TorManager) config.Node {
	return config.Node{
		ID:       "tor-auto",
		Name:     "Tor Network",
		Protocol: config.ProtocolTor,
		Host:     "127.0.0.1",
		Port:     tm.GetSOCKSPort(),
		Enabled:  true,
	}
}

// GetTorExecutableVersion returns the version of the Tor executable
func GetTorExecutableVersion() (string, error) {
	torPath, err := exec.LookPath("tor")
	if err != nil {
		return "", err
	}

	cmd := exec.Command(torPath, "--version")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(output)), nil
}

// CheckTorInstalled checks if Tor is installed and available
func CheckTorInstalled() bool {
	_, err := exec.LookPath("tor")
	if err == nil {
		return true
	}

	// Check common locations
	possiblePaths := []string{
		"/usr/bin/tor",
		"/usr/local/bin/tor",
		"/opt/tor/bin/tor",
	}
	for _, p := range possiblePaths {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}

	return false
}

// ParseTorLog parses Tor log output for important events
func ParseTorLog(logLine string) *TorEvent {
	if strings.Contains(logLine, "Bootstrapped 100%") {
		return &TorEvent{Type: "ready", Message: "Tor is fully bootstrapped"}
	}
	if strings.Contains(logLine, "Opening Socks listener") {
		parts := strings.Fields(logLine)
		for i, p := range parts {
			if p == "on" && i+1 < len(parts) {
				port, _ := strconv.Atoi(strings.TrimPrefix(parts[i+1], "127.0.0.1:"))
				return &TorEvent{Type: "socks_ready", Port: port}
			}
		}
	}
	if strings.Contains(logLine, "New circuit established") {
		return &TorEvent{Type: "new_circuit", Message: "New circuit established"}
	}
	return nil
}

// TorEvent represents a Tor log event
type TorEvent struct {
	Type    string
	Message string
	Port    int
}
