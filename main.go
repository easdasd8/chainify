package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"chainify/internal/chain"
	"chainify/internal/config"
	"chainify/internal/healthcheck"
	"chainify/internal/systemproxy"
	"chainify/internal/tor"
	"chainify/internal/vpn"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend
var assets embed.FS

// App struct - main application structure for Wails
type App struct {
	ctx           context.Context
	configMgr     *config.ConfigManager
	chainMgr      *chain.ChainManager
	healthCheck   *healthcheck.HealthChecker
	torMgr        *tor.TorManager
	systemProxy   *systemproxy.SystemProxyManager
	vpnServer     *vpn.VPNServer
	localProxy    *LocalProxy // Local proxy server for proxy mode
}

// LocalProxy represents a local proxy server that accepts connections and forwards through chains
type LocalProxy struct {
	listenAddr string
	listener   net.Listener
	isRunning  bool
	mu         sync.Mutex
	ctx        context.Context
	cancel     context.CancelFunc
	upstream   string
}

// NewLocalProxy creates a new local proxy server
func NewLocalProxy(listenAddr string) *LocalProxy {
	ctx, cancel := context.WithCancel(context.Background())
	return &LocalProxy{
		listenAddr: listenAddr,
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Start starts the local proxy server
func (lp *LocalProxy) Start(upstreamChain string) error {
	lp.mu.Lock()
	defer lp.mu.Unlock()

	if lp.isRunning {
		return fmt.Errorf("local proxy is already running")
	}

	lp.upstream = upstreamChain

	ln, err := net.Listen("tcp", lp.listenAddr)
	if err != nil {
		return fmt.Errorf("failed to start local proxy: %v", err)
	}

	lp.listener = ln
	lp.isRunning = true

	go lp.acceptConnections()

	fmt.Printf("Local proxy started on %s\n", lp.listenAddr)
	return nil
}

// Stop stops the local proxy server
func (lp *LocalProxy) Stop() error {
	lp.mu.Lock()
	defer lp.mu.Unlock()

	if !lp.isRunning {
		return nil
	}

	lp.cancel()

	if lp.listener != nil {
		lp.listener.Close()
	}

	lp.isRunning = false
	fmt.Println("Local proxy stopped")
	return nil
}

// acceptConnections accepts and handles incoming connections
func (lp *LocalProxy) acceptConnections() {
	for {
		select {
		case <-lp.ctx.Done():
			return
		default:
			conn, err := lp.listener.Accept()
			if err != nil {
				if lp.ctx.Err() != nil {
					return
				}
				continue
			}
			go lp.handleConnection(conn)
		}
	}
}

// handleConnection handles a single connection
func (lp *LocalProxy) handleConnection(conn net.Conn) {
	defer conn.Close()
	// In full implementation, forward through upstream chain
	// For now, just close after a delay
	time.Sleep(100 * time.Millisecond)
}

// IsRunning returns whether the local proxy is running
func (lp *LocalProxy) IsRunning() bool {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	return lp.isRunning
}

// GetStatus returns local proxy status
func (lp *LocalProxy) GetStatus() map[string]interface{} {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	return map[string]interface{}{
		"running":    lp.isRunning,
		"listen_addr": lp.listenAddr,
		"upstream":   lp.upstream,
	}
}

// NewApp creates a new App instance
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Initialize configuration manager
	var err error
	a.configMgr, err = config.NewConfigManager("config.json")
	if err != nil {
		fmt.Printf("Warning: Could not load config: %v\n", err)
		a.configMgr, _ = config.NewConfigManager("config.json")
	}

	// Initialize chain manager
	a.chainMgr, err = chain.NewChainManager(a.configMgr)
	if err != nil {
		fmt.Printf("Warning: Could not create chain manager: %v\n", err)
	}

	// Start chain manager
	if a.chainMgr != nil {
		a.chainMgr.Start()
	}

	// Initialize health checker
	cfg := a.configMgr.GetConfig()
	a.healthCheck = healthcheck.NewHealthChecker(a.chainMgr)

	// Initialize Tor manager
	a.torMgr = tor.NewTorManager(cfg.Global)

	// Initialize system proxy manager
	sysProxyCfg := &systemproxy.SystemProxyConfig{
		Host:       cfg.Global.SystemProxy.Host,
		Port:       cfg.Global.SystemProxy.Port,
		UseHTTPS:   true,
		BypassList: []string{"localhost", "127.0.0.1", "::1"},
	}
	a.systemProxy = systemproxy.NewSystemProxyManager(sysProxyCfg)

	// Initialize VPN server
	vpnCfg := vpn.DefaultVPNConfig()
	a.vpnServer = vpn.NewVPNServer(vpnCfg)

	// Initialize local proxy server (for proxy mode)
	listenAddr := fmt.Sprintf("%s:%d", cfg.Global.SystemProxy.Host, cfg.Global.SystemProxy.Port)
	a.localProxy = NewLocalProxy(listenAddr)
}

// shutdown is called when the app exits
func (a *App) shutdown(ctx context.Context) {
	if a.chainMgr != nil {
		a.chainMgr.Stop()
	}
	if a.torMgr != nil {
		a.torMgr.Stop()
	}
	if a.systemProxy != nil && a.systemProxy.IsEnabled() {
		a.systemProxy.Disable()
	}
	if a.vpnServer != nil && a.vpnServer.IsRunning() {
		a.vpnServer.Stop()
	}
	if a.localProxy != nil && a.localProxy.IsRunning() {
		a.localProxy.Stop()
	}
}

// GetConfig returns the current configuration
func (a *App) GetConfig() config.Config {
	return *a.configMgr.GetConfig()
}

// GetNodes returns all configured proxy nodes
func (a *App) GetNodes() []config.Node {
	return a.configMgr.GetConfig().Nodes
}

// GetChains returns all configured chains
func (a *App) GetChains() []config.ChainConfig {
	return a.configMgr.GetConfig().Chains
}

// AddNode adds a new proxy node
func (a *App) AddNode(node config.Node) error {
	return a.configMgr.AddNode(node)
}

// RemoveNode removes a proxy node
func (a *App) RemoveNode(nodeID string) error {
	return a.configMgr.RemoveNode(nodeID)
}

// UpdateNode updates an existing proxy node
func (a *App) UpdateNode(node config.Node) error {
	return a.configMgr.UpdateNode(node)
}

// ToggleNodeEnabled toggles a node's enabled state
func (a *App) ToggleNodeEnabled(nodeID string) error {
	return a.configMgr.ToggleNodeEnabled(nodeID)
}

// AddChain adds a new proxy chain
func (a *App) AddChain(chainConfig config.ChainConfig) error {
	return a.configMgr.AddChain(chainConfig)
}

// RemoveChain removes a proxy chain
func (a *App) RemoveChain(chainID string) error {
	return a.configMgr.RemoveChain(chainID)
}

// GetChainStatus returns detailed status of a chain
func (a *App) GetChainStatus(chainID string) map[string]interface{} {
	if a.chainMgr == nil {
		return map[string]interface{}{"error": "chain manager not initialized"}
	}

	chain := a.chainMgr.GetChain(chainID)
	if chain == nil {
		return map[string]interface{}{"error": "chain not found"}
	}

	return chain.GetChainInfo()
}

// GetAllChainStatuses returns status of all chains
func (a *App) GetAllChainStatuses() []map[string]interface{} {
	if a.chainMgr == nil {
		return []map[string]interface{}{}
	}

	chains := a.chainMgr.GetAllChains()
	result := make([]map[string]interface{}, len(chains))
	for i, c := range chains {
		result[i] = c.GetChainInfo()
	}
	return result
}

// StartTor starts the Tor daemon
func (a *App) StartTor() error {
	if a.torMgr == nil {
		return fmt.Errorf("tor manager not initialized")
	}
	return a.torMgr.Start(a.ctx)
}

// StopTor stops the Tor daemon
func (a *App) StopTor() error {
	if a.torMgr == nil {
		return nil
	}
	return a.torMgr.Stop()
}

// GetTorStatus returns the current Tor status
func (a *App) GetTorStatus() tor.TorStatus {
	if a.torMgr == nil {
		return tor.TorStatus{State: "not_initialized"}
	}
	return a.torMgr.GetStatus()
}

// IsTorInstalled checks if Tor is installed
func (a *App) IsTorInstalled() bool {
	return tor.CheckTorInstalled()
}

// GetTorVersion returns the Tor version
func (a *App) GetTorVersion() string {
	version, err := tor.GetTorExecutableVersion()
	if err != nil {
		return "Not installed"
	}
	return version
}

// SetOperationMode sets the global operation mode
func (a *App) SetOperationMode(mode string) error {
	var opMode config.OperationMode
	switch mode {
	case "system":
		opMode = config.ModeSystemProxy
	case "vpn":
		opMode = config.ModeVPN
	case "direct":
		opMode = config.ModeDirect
	default:
		return fmt.Errorf("unknown mode: %s", mode)
	}
	return a.configMgr.SetOperationMode(opMode)
}

// GetOperationMode returns the current operation mode
func (a *App) GetOperationMode() string {
	return string(a.configMgr.GetConfig().Global.OperationMode)
}

// RunHealthCheck runs an immediate health check on all chains
func (a *App) RunHealthCheck() map[string]interface{} {
	if a.chainMgr == nil || a.healthCheck == nil {
		return map[string]interface{}{"error": "not initialized"}
	}

	a.healthCheck.CheckAllChains()

	statuses := a.healthCheck.GetAllHealthStatuses()
	result := make(map[string]interface{})
	for id, status := range statuses {
		result[id] = map[string]interface{}{
			"healthy":      status.Healthy,
			"latency_ms":   status.LatencyMs,
			"success_rate": status.SuccessRate,
			"error":        status.Error,
		}
	}

	return result
}

// GetHealthSummary returns health summary for all chains
func (a *App) GetHealthSummary() []map[string]interface{} {
	if a.chainMgr == nil || a.healthCheck == nil {
		return []map[string]interface{}{}
	}

	chains := a.chainMgr.GetAllChains()
	result := make([]map[string]interface{}, len(chains))
	for i, c := range chains {
		result[i] = a.healthCheck.GetChainHealthSummary(c)
	}
	return result
}

// NewIdentity requests a new Tor identity
func (a *App) NewIdentity() error {
	if a.torMgr == nil {
		return fmt.Errorf("tor manager not initialized")
	}
	return a.torMgr.NewIdentity()
}

// GetAppVersion returns the application version
func (a *App) GetAppVersion() string {
	return "1.0.0"
}

// SaveConfig saves the current configuration
func (a *App) SaveConfig() error {
	return a.configMgr.Save()
}

// ReloadConfig reloads configuration from file
func (a *App) ReloadConfig() error {
	return a.configMgr.Load()
}

// ==================== System Proxy Methods ====================

// EnableSystemProxy enables system-wide proxy settings
func (a *App) EnableSystemProxy() error {
	if a.systemProxy == nil {
		return fmt.Errorf("system proxy manager not initialized")
	}
	return a.systemProxy.Enable()
}

// DisableSystemProxy disables system-wide proxy settings
func (a *App) DisableSystemProxy() error {
	if a.systemProxy == nil {
		return nil
	}
	return a.systemProxy.Disable()
}

// GetSystemProxyStatus returns system proxy status
func (a *App) GetSystemProxyStatus() map[string]interface{} {
	if a.systemProxy == nil {
		return map[string]interface{}{"error": "not initialized"}
	}
	return a.systemProxy.GetStatus()
}

// UpdateSystemProxyConfig updates system proxy configuration
func (a *App) UpdateSystemProxyConfig(host string, port int, useHTTPS bool, bypassList []string) error {
	if a.systemProxy == nil {
		return fmt.Errorf("system proxy manager not initialized")
	}
	cfg := &systemproxy.SystemProxyConfig{
		Host:       host,
		Port:       port,
		UseHTTPS:   useHTTPS,
		BypassList: bypassList,
	}
	return a.systemProxy.UpdateConfig(cfg)
}

// ==================== VPN Mode Methods ====================

// StartVPNMode starts VPN mode - all traffic routed through VPN interface
func (a *App) StartVPNMode(upstreamChainID string) error {
	if a.vpnServer == nil {
		return fmt.Errorf("VPN server not initialized")
	}

	// Get upstream proxy address from chain
	upstreamAddr := ""
	if upstreamChainID != "" && a.chainMgr != nil {
		chain := a.chainMgr.GetChain(upstreamChainID)
		if chain != nil {
			// Use chain's listen address as upstream
			info := chain.GetChainInfo()
			if addr, ok := info["listen_addr"].(string); ok {
				upstreamAddr = addr
			}
		}
	}

	return a.vpnServer.Start(upstreamAddr)
}

// StopVPNMode stops VPN mode
func (a *App) StopVPNMode() error {
	if a.vpnServer == nil {
		return nil
	}
	return a.vpnServer.Stop()
}

// GetVPNStatus returns VPN status
func (a *App) GetVPNStatus() map[string]interface{} {
	if a.vpnServer == nil {
		return map[string]interface{}{"error": "not initialized"}
	}
	return a.vpnServer.GetStats()
}

// UpdateVPNConfig updates VPN configuration
func (a *App) UpdateVPNConfig(deviceName, ipAddress, netmask string, routes []string, dns []string) error {
	if a.vpnServer == nil {
		return fmt.Errorf("VPN server not initialized")
	}
	// Stop current VPN if running
	if a.vpnServer.IsRunning() {
		a.vpnServer.Stop()
	}
	// Note: In full implementation, would update config and restart
	return fmt.Errorf("VPN config update requires restart - stop and start VPN again")
}

// ==================== Local Proxy Mode Methods ====================

// StartProxyMode starts local proxy server - app acts as a proxy
func (a *App) StartProxyMode(upstreamChainID string) error {
	if a.localProxy == nil {
		return fmt.Errorf("local proxy not initialized")
	}

	// Get upstream proxy address from chain
	upstreamAddr := ""
	if upstreamChainID != "" && a.chainMgr != nil {
		chain := a.chainMgr.GetChain(upstreamChainID)
		if chain != nil {
			info := chain.GetChainInfo()
			if addr, ok := info["listen_addr"].(string); ok {
				upstreamAddr = addr
			}
		}
	}

	return a.localProxy.Start(upstreamAddr)
}

// StopProxyMode stops local proxy server
func (a *App) StopProxyMode() error {
	if a.localProxy == nil {
		return nil
	}
	return a.localProxy.Stop()
}

// GetProxyModeStatus returns local proxy status
func (a *App) GetProxyModeStatus() map[string]interface{} {
	if a.localProxy == nil {
		return map[string]interface{}{"error": "not initialized"}
	}
	return a.localProxy.GetStatus()
}

// ==================== Individual Proxy Usage Methods ====================

// UseNodeAsProxy starts using a single node as a standalone proxy
func (a *App) UseNodeAsProxy(nodeID string) (string, error) {
	if a.chainMgr == nil {
		return "", fmt.Errorf("chain manager not initialized")
	}

	node := a.configMgr.GetNode(nodeID)
	if node == nil {
		return "", fmt.Errorf("node not found: %s", nodeID)
	}

	// Create a temporary single-node chain
	chainID := "single_" + nodeID
	existingChain := a.chainMgr.GetChain(chainID)
	
	if existingChain != nil {
		// Chain already exists, just return its address
		info := existingChain.GetChainInfo()
		if addr, ok := info["listen_addr"].(string); ok {
			return addr, nil
		}
	}

	// Create new single-node chain
	newChain := config.ChainConfig{
		ID:      chainID,
		Name:    "Single: " + node.Name,
		NodeIDs: []string{nodeID},
		Enabled: true,
	}

	if err := a.configMgr.AddChain(newChain); err != nil {
		return "", err
	}

	// The chain manager will pick this up automatically
	// Return the expected listen address
	return fmt.Sprintf("127.0.0.1:%d", 10000+len(a.chainMgr.GetAllChains())), nil
}

// StopUsingNode stops using a node as standalone proxy
func (a *App) StopUsingNode(nodeID string) error {
	chainID := "single_" + nodeID
	return a.configMgr.RemoveChain(chainID)
}

// GetActiveModes returns all currently active modes
func (a *App) GetActiveModes() map[string]interface{} {
	result := map[string]interface{}{
		"system_proxy_enabled": false,
		"vpn_enabled":          false,
		"proxy_mode_enabled":   false,
		"active_chains":        []string{},
	}

	if a.systemProxy != nil {
		result["system_proxy_enabled"] = a.systemProxy.IsEnabled()
	}

	if a.vpnServer != nil {
		result["vpn_enabled"] = a.vpnServer.IsRunning()
	}

	if a.localProxy != nil {
		result["proxy_mode_enabled"] = a.localProxy.IsRunning()
	}

	if a.chainMgr != nil {
		chains := a.chainMgr.GetAllChains()
		activeChains := []string{}
		for _, c := range chains {
			info := c.GetChainInfo()
			if enabled, ok := info["enabled"].(bool); ok && enabled {
				activeChains = append(activeChains, c.ID)
			}
		}
		result["active_chains"] = activeChains
	}

	return result
}

// ImportConfig imports configuration from a file
func (a *App) ImportConfig(filePath string) error {
	tempMgr, err := config.NewConfigManager(filePath)
	if err != nil {
		return err
	}

	currentCfg := a.configMgr.GetConfig()
	importedCfg := tempMgr.GetConfig()

	currentCfg.Nodes = importedCfg.Nodes
	currentCfg.Chains = importedCfg.Chains

	return a.configMgr.Save()
}

// ExportConfig exports current configuration to a file
func (a *App) ExportConfig(filePath string) error {
	return fmt.Errorf("use SaveConfig instead")
}

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "Chainify - Proxy Manager",
		Width:     1200,
		Height:    800,
		MinWidth:  900,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 10, G: 31, B: 10, A: 255},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}
