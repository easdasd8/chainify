package config

import (
	"encoding/json"
	"os"
	"sync"
)

// OperationMode defines the mode of operation for the proxy manager
type OperationMode string

const (
	ModeSystemProxy OperationMode = "system"
	ModeVPN         OperationMode = "vpn"
	ModeDirect      OperationMode = "direct"
)

// ProxyProtocol defines supported proxy protocols
type ProxyProtocol string

const (
	ProtocolTor     ProxyProtocol = "tor"
	ProtocolSOCKS4  ProxyProtocol = "socks4"
	ProtocolSOCKS5  ProxyProtocol = "socks5"
	ProtocolHTTP    ProxyProtocol = "http"
	ProtocolHTTPS   ProxyProtocol = "https"
	ProtocolVLESS   ProxyProtocol = "vless"
	ProtocolVMess   ProxyProtocol = "vmess"
	ProtocolReality ProxyProtocol = "reality"
	ProtocolTrojan  ProxyProtocol = "trojan"
)

// Node represents a single proxy node configuration
type Node struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Protocol ProxyProtocol `json:"protocol"`
	Host     string        `json:"host"`
	Port     int           `json:"port"`
	Username string        `json:"username,omitempty"`
	Password string        `json:"password,omitempty"`
	UUID     string        `json:"uuid,omitempty"` // For VLESS/VMess
	Path     string        `json:"path,omitempty"` // For Reality/VMess
	SNI      string        `json:"sni,omitempty"`  // Server Name Indication
	Enabled  bool          `json:"enabled"`
}

// ChainConfig represents a proxy chain configuration
type ChainConfig struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	NodeIDs []string `json:"node_ids"`
	Enabled bool     `json:"enabled"`
}

// GlobalConfig represents the global application configuration
type GlobalConfig struct {
	OperationMode OperationMode `json:"operation_mode"`
	SystemProxy   struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	} `json:"system_proxy"`
	HealthCheck struct {
		Enabled        bool `json:"enabled"`
		IntervalSecs   int  `json:"interval_secs"`
		TimeoutSecs    int  `json:"timeout_secs"`
		MaxRetries     int  `json:"max_retries"`
		AutoRemoveBad  bool `json:"auto_remove_bad"`
		BypassOnFailure bool `json:"bypass_on_failure"`
	} `json:"health_check"`
	TorConfig struct {
		Enabled       bool   `json:"enabled"`
		DataDir       string `json:"data_dir"`
		ControlPort   int    `json:"control_port"`
		SOCKSPort     int    `json:"socks_port"`
		UseBridges    bool   `json:"use_bridges"`
		CountryCode   string `json:"country_code"`
	} `json:"tor_config"`
	Logging struct {
		Level  string `json:"level"`
		Format string `json:"format"`
		File   string `json:"file"`
	} `json:"logging"`
}

// Config represents the complete application configuration
type Config struct {
	Global  GlobalConfig  `json:"global"`
	Nodes   []Node        `json:"nodes"`
	Chains  []ChainConfig `json:"chains"`
	Version string        `json:"version"`
}

// ConfigManager handles configuration loading and saving
type ConfigManager struct {
	configPath string
	config     *Config
	mu         sync.RWMutex
}

// NewConfigManager creates a new configuration manager
func NewConfigManager(configPath string) (*ConfigManager, error) {
	cm := &ConfigManager{
		configPath: configPath,
		config:     getDefaultConfig(),
	}

	if _, err := os.Stat(configPath); err == nil {
		if err := cm.Load(); err != nil {
			return nil, err
		}
	}

	return cm, nil
}

// getDefaultConfig returns the default configuration
func getDefaultConfig() *Config {
	return &Config{
		Global: GlobalConfig{
			OperationMode: ModeDirect,
			SystemProxy: struct {
				Host string `json:"host"`
				Port int    `json:"port"`
			}{
				Host: "127.0.0.1",
				Port: 8080,
			},
			HealthCheck: struct {
				Enabled        bool `json:"enabled"`
				IntervalSecs   int  `json:"interval_secs"`
				TimeoutSecs    int  `json:"timeout_secs"`
				MaxRetries     int  `json:"max_retries"`
				AutoRemoveBad  bool `json:"auto_remove_bad"`
				BypassOnFailure bool `json:"bypass_on_failure"`
			}{
				Enabled:        true,
				IntervalSecs:   60,
				TimeoutSecs:    10,
				MaxRetries:     3,
				AutoRemoveBad:  false,
				BypassOnFailure: true,
			},
			TorConfig: struct {
				Enabled       bool   `json:"enabled"`
				DataDir       string `json:"data_dir"`
				ControlPort   int    `json:"control_port"`
				SOCKSPort     int    `json:"socks_port"`
				UseBridges    bool   `json:"use_bridges"`
				CountryCode   string `json:"country_code"`
			}{
				Enabled:     false,
				DataDir:     "./tor_data",
				ControlPort: 9051,
				SOCKSPort:   9050,
				UseBridges:  false,
				CountryCode: "",
			},
			Logging: struct {
				Level  string `json:"level"`
				Format string `json:"format"`
				File   string `json:"file"`
			}{
				Level:  "info",
				Format: "json",
				File:   "chainify.log",
			},
		},
		Nodes:   []Node{},
		Chains:  []ChainConfig{},
		Version: "1.0.0",
	}
}

// Load loads configuration from file
func (cm *ConfigManager) Load() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	data, err := os.ReadFile(cm.configPath)
	if err != nil {
		return err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return err
	}

	cm.config = &cfg
	return nil
}

// Save saves configuration to file
func (cm *ConfigManager) Save() error {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	data, err := json.MarshalIndent(cm.config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(cm.configPath, data, 0644)
}

// GetConfig returns the current configuration
func (cm *ConfigManager) GetConfig() *Config {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.config
}

// AddNode adds a new node to the configuration
func (cm *ConfigManager) AddNode(node Node) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.config.Nodes = append(cm.config.Nodes, node)
	return cm.Save()
}

// RemoveNode removes a node from the configuration
func (cm *ConfigManager) RemoveNode(nodeID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	for i, node := range cm.config.Nodes {
		if node.ID == nodeID {
			cm.config.Nodes = append(cm.config.Nodes[:i], cm.config.Nodes[i+1:]...)
			return cm.Save()
		}
	}
	return nil
}

// UpdateNode updates an existing node
func (cm *ConfigManager) UpdateNode(node Node) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	for i, n := range cm.config.Nodes {
		if n.ID == node.ID {
			cm.config.Nodes[i] = node
			return cm.Save()
		}
	}
	return nil
}

// GetNode returns a node by ID
func (cm *ConfigManager) GetNode(nodeID string) *Node {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	for _, node := range cm.config.Nodes {
		if node.ID == nodeID {
			return &node
		}
	}
	return nil
}

// AddChain adds a new chain configuration
func (cm *ConfigManager) AddChain(chain ChainConfig) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.config.Chains = append(cm.config.Chains, chain)
	return cm.Save()
}

// RemoveChain removes a chain from the configuration
func (cm *ConfigManager) RemoveChain(chainID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	for i, chain := range cm.config.Chains {
		if chain.ID == chainID {
			cm.config.Chains = append(cm.config.Chains[:i], cm.config.Chains[i+1:]...)
			return cm.Save()
		}
	}
	return nil
}

// GetChain returns a chain by ID
func (cm *ConfigManager) GetChain(chainID string) *ChainConfig {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	for _, chain := range cm.config.Chains {
		if chain.ID == chainID {
			return &chain
		}
	}
	return nil
}

// SetOperationMode sets the global operation mode
func (cm *ConfigManager) SetOperationMode(mode OperationMode) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.config.Global.OperationMode = mode
	return cm.Save()
}

// ToggleNodeEnabled toggles a node's enabled state
func (cm *ConfigManager) ToggleNodeEnabled(nodeID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	for i, node := range cm.config.Nodes {
		if node.ID == nodeID {
			cm.config.Nodes[i].Enabled = !node.Enabled
			return cm.Save()
		}
	}
	return nil
}
