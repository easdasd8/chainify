package systemproxy

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"sync"
)

// SystemProxyConfig holds system proxy configuration
type SystemProxyConfig struct {
	Host       string
	Port       int
	UseHTTPS   bool
	BypassList []string // Hosts to bypass proxy
}

// DefaultSystemProxyConfig returns default system proxy configuration
func DefaultSystemProxyConfig() *SystemProxyConfig {
	return &SystemProxyConfig{
		Host:       "127.0.0.1",
		Port:       8080,
		UseHTTPS:   true,
		BypassList: []string{"localhost", "127.0.0.1", "::1"},
	}
}

// SystemProxyManager manages system-wide proxy settings
type SystemProxyManager struct {
	config    *SystemProxyConfig
	isActive  bool
	mu        sync.Mutex
	ctx       context.Context
	cancel    context.CancelFunc
	originalState map[string]string // Store original settings for restoration
}

// NewSystemProxyManager creates a new system proxy manager
func NewSystemProxyManager(config *SystemProxyConfig) *SystemProxyManager {
	if config == nil {
		config = DefaultSystemProxyConfig()
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &SystemProxyManager{
		config:        config,
		ctx:           ctx,
		cancel:        cancel,
		originalState: make(map[string]string),
	}
}

// Enable enables system-wide proxy settings
func (s *SystemProxyManager) Enable() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isActive {
		return fmt.Errorf("system proxy is already enabled")
	}

	// Save original state first
	s.saveOriginalState()

	var err error
	switch runtime.GOOS {
	case "windows":
		err = s.enableWindows()
	case "darwin":
		err = s.enableMacOS()
	case "linux":
		err = s.enableLinux()
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}

	if err != nil {
		return err
	}

	s.isActive = true
	fmt.Printf("System proxy enabled: %s:%d\n", s.config.Host, s.config.Port)
	return nil
}

// Disable disables system-wide proxy settings and restores original state
func (s *SystemProxyManager) Disable() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isActive {
		return nil
	}

	var err error
	switch runtime.GOOS {
	case "windows":
		err = s.disableWindows()
	case "darwin":
		err = s.disableMacOS()
	case "linux":
		err = s.disableLinux()
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}

	if err != nil {
		return err
	}

	s.isActive = false
	fmt.Println("System proxy disabled")
	return nil
}

// saveOriginalState saves the current proxy configuration
func (s *SystemProxyManager) saveOriginalState() {
	switch runtime.GOOS {
	case "windows":
		s.saveWindowsState()
	case "darwin":
		s.saveMacOSState()
	case "linux":
		s.saveLinuxState()
	}
}

// Windows implementations
func (s *SystemProxyManager) enableWindows() error {
	proxyAddr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	
	// Enable proxy via registry
	cmd := exec.Command("reg", "add", 
		"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings",
		"/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "1", "/f")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to enable proxy: %v", err)
	}

	// Set proxy server
	cmd = exec.Command("reg", "add",
		"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings",
		"/v", "ProxyServer", "/t", "REG_SZ", "/d", proxyAddr, "/f")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set proxy server: %v", err)
	}

	// Set bypass list
	if len(s.config.BypassList) > 0 {
		bypass := strings.Join(s.config.BypassList, ";")
		cmd = exec.Command("reg", "add",
			"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings",
			"/v", "ProxyOverride", "/t", "REG_SZ", "/d", bypass, "/f")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to set bypass list: %v", err)
		}
	}

	// Notify WinHTTP of changes
	cmd = exec.Command("netsh", "winhttp", "import", "proxy", "source=ie")
	_ = cmd.Run()

	return nil
}

func (s *SystemProxyManager) disableWindows() error {
	// Disable proxy via registry
	cmd := exec.Command("reg", "add",
		"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings",
		"/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "0", "/f")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to disable proxy: %v", err)
	}

	// Restore original state if available
	if orig, ok := s.originalState["ProxyServer"]; ok && orig != "" {
		cmd = exec.Command("reg", "add",
			"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings",
			"/v", "ProxyServer", "/t", "REG_SZ", "/d", orig, "/f")
		_ = cmd.Run()
	} else {
		cmd = exec.Command("reg", "delete",
			"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings",
			"/v", "ProxyServer", "/f")
		_ = cmd.Run()
	}

	// Notify WinHTTP
	cmd = exec.Command("netsh", "winhttp", "reset", "proxy")
	_ = cmd.Run()

	return nil
}

func (s *SystemProxyManager) saveWindowsState() {
	// Read current proxy settings
	cmd := exec.Command("reg", "query",
		"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings",
		"/v", "ProxyServer")
	output, err := cmd.Output()
	if err == nil {
		parts := strings.Fields(string(output))
		if len(parts) >= 3 {
			s.originalState["ProxyServer"] = parts[2]
		}
	}

	cmd = exec.Command("reg", "query",
		"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings",
		"/v", "ProxyOverride")
	output, err = cmd.Output()
	if err == nil {
		parts := strings.Fields(string(output))
		if len(parts) >= 3 {
			s.originalState["ProxyOverride"] = parts[2]
		}
	}
}

// macOS implementations
func (s *SystemProxyManager) enableMacOS() error {
	// Get network services
	cmd := exec.Command("networksetup", "-listallnetworkservices")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to list network services: %v", err)
	}

	services := strings.Split(strings.TrimSpace(string(output)), "\n")
	
	for _, service := range services {
		service = strings.TrimSpace(service)
		if service == "" || strings.HasPrefix(service, "*") {
			continue
		}

		// Set HTTP proxy
		httpCmd := exec.Command("networksetup", "-setwebproxy", service, s.config.Host, fmt.Sprintf("%d", s.config.Port))
		_ = httpCmd.Run()

		// Set HTTPS proxy
		if s.config.UseHTTPS {
			httpsCmd := exec.Command("networksetup", "-setsecurewebproxy", service, s.config.Host, fmt.Sprintf("%d", s.config.Port))
			_ = httpsCmd.Run()
		}

		// Set bypass list
		if len(s.config.BypassList) > 0 {
			bypass := strings.Join(s.config.BypassList, ",")
			bypassCmd := exec.Command("networksetup", "-setproxybypassdomains", service, bypass)
			_ = bypassCmd.Run()
		}
	}

	return nil
}

func (s *SystemProxyManager) disableMacOS() error {
	cmd := exec.Command("networksetup", "-listallnetworkservices")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to list network services: %v", err)
	}

	services := strings.Split(strings.TrimSpace(string(output)), "\n")
	
	for _, service := range services {
		service = strings.TrimSpace(service)
		if service == "" || strings.HasPrefix(service, "*") {
			continue
		}

		// Disable HTTP proxy
		httpCmd := exec.Command("networksetup", "-setwebproxystate", service, "off")
		_ = httpCmd.Run()

		// Disable HTTPS proxy
		httpsCmd := exec.Command("networksetup", "-setsecurewebproxystate", service, "off")
		_ = httpsCmd.Run()
	}

	return nil
}

func (s *SystemProxyManager) saveMacOSState() {
	// Save current macOS proxy state (simplified)
	cmd := exec.Command("networksetup", "-listallnetworkservices")
	output, err := cmd.Output()
	if err != nil {
		return
	}

	services := strings.Split(strings.TrimSpace(string(output)), "\n")
	
	for _, service := range services {
		service = strings.TrimSpace(service)
		if service == "" || strings.HasPrefix(service, "*") {
			continue
		}

		// Get current HTTP proxy
		httpCmd := exec.Command("networksetup", "-getwebproxy", service)
		output, _ := httpCmd.Output()
		s.originalState[service+"_http"] = string(output)

		// Get current HTTPS proxy
		httpsCmd := exec.Command("networksetup", "-getsecurewebproxy", service)
		output, _ = httpsCmd.Output()
		s.originalState[service+"_https"] = string(output)
	}
}

// Linux implementations
func (s *SystemProxyManager) enableLinux() error {
	proxyAddr := fmt.Sprintf("http://%s:%d", s.config.Host, s.config.Port)
	httpsProxyAddr := fmt.Sprintf("https://%s:%d", s.config.Host, s.config.Port)
	
	// Set environment variables (affects new sessions)
	cmd := exec.Command("gsettings", "set", "org.gnome.system.proxy", "mode", "manual")
	if err := cmd.Run(); err != nil {
		// Try KDE
		cmd = exec.Command("kwriteconfig5", "--file", "kioslaverc", "--group", "Proxy Settings", "--key", "ProxyType", "1")
		_ = cmd.Run()
	}

	// Set HTTP proxy
	cmd = exec.Command("gsettings", "set", "org.gnome.system.proxy.http", "host", s.config.Host)
	_ = cmd.Run()
	cmd = exec.Command("gsettings", "set", "org.gnome.system.proxy.http", "port", fmt.Sprintf("%d", s.config.Port))
	_ = cmd.Run()

	// Set HTTPS proxy
	if s.config.UseHTTPS {
		cmd = exec.Command("gsettings", "set", "org.gnome.system.proxy.https", "host", s.config.Host)
		_ = cmd.Run()
		cmd = exec.Command("gsettings", "set", "org.gnome.system.proxy.https", "port", fmt.Sprintf("%d", s.config.Port))
		_ = cmd.Run()
	}

	// Set bypass list
	if len(s.config.BypassList) > 0 {
		bypass := strings.Join(s.config.BypassList, ",")
		cmd = exec.Command("gsettings", "set", "org.gnome.system.proxy", "ignore-hosts", fmt.Sprintf("['%s']", bypass))
		_ = cmd.Run()
	}

	// Also set environment variables for current session
	cmd = exec.Command("sh", "-c", fmt.Sprintf("export http_proxy=%s && export https_proxy=%s && export HTTP_PROXY=%s && export HTTPS_PROXY=%s", 
		proxyAddr, httpsProxyAddr, proxyAddr, httpsProxyAddr))
	_ = cmd.Run()

	return nil
}

func (s *SystemProxyManager) disableLinux() error {
	// Reset to no proxy
	cmd := exec.Command("gsettings", "set", "org.gnome.system.proxy", "mode", "none")
	_ = cmd.Run()

	// Clear environment variables
	cmd = exec.Command("sh", "-c", "unset http_proxy https_proxy HTTP_PROXY HTTPS_PROXY")
	_ = cmd.Run()

	return nil
}

func (s *SystemProxyManager) saveLinuxState() {
	// Get current GNOME proxy mode
	cmd := exec.Command("gsettings", "get", "org.gnome.system.proxy", "mode")
	output, err := cmd.Output()
	if err == nil {
		s.originalState["proxy_mode"] = strings.TrimSpace(string(output))
	}

	// Get current HTTP proxy
	cmd = exec.Command("gsettings", "get", "org.gnome.system.proxy.http", "host")
	output, err = cmd.Output()
	if err == nil {
		s.originalState["http_host"] = strings.TrimSpace(string(output))
	}

	cmd = exec.Command("gsettings", "get", "org.gnome.system.proxy.http", "port")
	output, err = cmd.Output()
	if err == nil {
		s.originalState["http_port"] = strings.TrimSpace(string(output))
	}
}

// IsEnabled returns whether system proxy is currently enabled
func (s *SystemProxyManager) IsEnabled() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.isActive
}

// GetConfig returns the current configuration
func (s *SystemProxyManager) GetConfig() *SystemProxyConfig {
	return s.config
}

// UpdateConfig updates the proxy configuration
func (s *SystemProxyManager) UpdateConfig(config *SystemProxyConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	wasActive := s.isActive
	
	if wasActive {
		// Disable with old config
		if err := s.Disable(); err != nil {
			return err
		}
	}
	
	s.config = config
	
	if wasActive {
		// Re-enable with new config
		if err := s.Enable(); err != nil {
			return err
		}
	}
	
	return nil
}

// GetStatus returns current status information
func (s *SystemProxyManager) GetStatus() map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	return map[string]interface{}{
		"enabled":     s.isActive,
		"host":        s.config.Host,
		"port":        s.config.Port,
		"use_https":   s.config.UseHTTPS,
		"bypass_list": s.config.BypassList,
		"os":          runtime.GOOS,
	}
}
