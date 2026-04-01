package main

import (
	"context"
	"fmt"

	"chainify/internal/chain"
	"chainify/internal/config"
	"chainify/internal/healthcheck"
	"chainify/internal/tor"
)

// App struct - main application structure for Wails
type App struct {
	ctx         context.Context
	configMgr   *config.ConfigManager
	chainMgr    *chain.ChainManager
	healthCheck *healthcheck.HealthChecker
	torMgr      *tor.TorManager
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
}

// shutdown is called when the app exits
func (a *App) shutdown(ctx context.Context) {
	if a.chainMgr != nil {
		a.chainMgr.Stop()
	}
	if a.torMgr != nil {
		a.torMgr.Stop()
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
			"healthy":     status.Healthy,
			"latency_ms":  status.LatencyMs,
			"success_rate": status.SuccessRate,
			"error":       status.Error,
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

// ImportConfig imports configuration from a file
func (a *App) ImportConfig(filePath string) error {
	// Create a temporary config manager to load the file
	tempMgr, err := config.NewConfigManager(filePath)
	if err != nil {
		return err
	}

	// Copy nodes and chains to current config
	currentCfg := a.configMgr.GetConfig()
	importedCfg := tempMgr.GetConfig()

	currentCfg.Nodes = importedCfg.Nodes
	currentCfg.Chains = importedCfg.Chains

	return a.configMgr.Save()
}

// ExportConfig exports current configuration to a file
func (a *App) ExportConfig(filePath string) error {
	// Create a temporary config manager with current config
	tempMgr, err := config.NewConfigManager(filePath)
	if err != nil {
		return err
	}

	currentCfg := a.configMgr.GetConfig()
	
	// This would need modification to save to a different path
	// For now, just return the current config as JSON
	_ = currentCfg
	_ = tempMgr
	
	return fmt.Errorf("export not fully implemented - use SaveConfig instead")
}
