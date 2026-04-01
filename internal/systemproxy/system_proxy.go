package systemproxy

import (
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
)

// Manager handles system-wide proxy settings
type Manager struct {
	originalHTTP  string
	originalHTTPS string
	originalSOCKS string
	listenAddr    string
}

// NewManager creates a new system proxy manager
func NewManager() *Manager {
	return &Manager{}
}

// SetSystemProxy configures the OS to use the local listener as the system proxy
func (m *Manager) SetSystemProxy(addr string) error {
	m.listenAddr = addr
	m.saveOriginalSettings()

	switch runtime.GOOS {
	case "windows":
		return m.setWindowsProxy(addr)
	case "darwin":
		return m.setMacOSProxy(addr)
	case "linux":
		return m.setLinuxProxy(addr)
	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}

// DisableSystemProxy reverts system proxy settings to original state
func (m *Manager) DisableSystemProxy() error {
	switch runtime.GOOS {
	case "windows":
		return m.restoreWindowsProxy()
	case "darwin":
		return m.restoreMacOSProxy()
	case "linux":
		return m.restoreLinuxProxy()
	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}

func (m *Manager) saveOriginalSettings() {
	if runtime.GOOS == "windows" {
		m.saveWindowsState()
	}
}

// saveWindowsState saves the current Windows proxy settings
func (m *Manager) saveWindowsState() {
	cmd := exec.Command("reg", "query",
		"HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings",
		"/v", "ProxyServer")
	output, err := cmd.Output()
	if err == nil {
		parts := strings.Fields(string(output))
		if len(parts) >= 3 {
			m.originalHTTP = parts[2]
		}
	}
}

// Windows Implementation
func (m *Manager) setWindowsProxy(addr string) error {
	u, err := url.Parse(addr)
	if err != nil {
		return err
	}
	proxyStr := u.Host

	cmd := exec.Command("reg", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`, "/v", "ProxyServer", "/t", "REG_SZ", "/d", proxyStr, "/f")
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("reg", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`, "/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "1", "/f")
	return cmd.Run()
}

func (m *Manager) restoreWindowsProxy() error {
	cmd := exec.Command("reg", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`, "/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "0", "/f")
	if err := cmd.Run(); err != nil {
		return err
	}

	if m.originalHTTP != "" {
		cmd = exec.Command("reg", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`, "/v", "ProxyServer", "/t", "REG_SZ", "/d", m.originalHTTP, "/f")
		return cmd.Run()
	}
	return nil
}

// macOS Implementation
func (m *Manager) setMacOSProxy(addr string) error {
	u, err := url.Parse(addr)
	if err != nil {
		return err
	}
	host := u.Hostname()
	port := u.Port()
	if port == "" {
		port = "8080"
	}

	service, err := m.getActiveMacOSService()
	if err != nil {
		return fmt.Errorf("could not find active network service: %v", err)
	}

	cmd := exec.Command("networksetup", "-setwebproxy", service, host, port)
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("networksetup", "-setsecurewebproxy", service, host, port)
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("networksetup", "-setsocksfirewallproxy", service, host, port)
	_ = cmd.Run()

	return nil
}

func (m *Manager) restoreMacOSProxy() error {
	service, err := m.getActiveMacOSService()
	if err != nil {
		return err
	}

	exec.Command("networksetup", "-setwebproxystate", service, "off").Run()
	exec.Command("networksetup", "-setsecurewebproxystate", service, "off").Run()
	exec.Command("networksetup", "-setsocksfirewallproxystate", service, "off").Run()
	return nil
}

func (m *Manager) getActiveMacOSService() (string, error) {
	cmd := exec.Command("networksetup", "-getcurrentnetworkservice")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	service := strings.TrimSpace(string(out))
	if service == "None" || service == "" {
		return "Wi-Fi", nil
	}
	return service, nil
}

// Linux Implementation (Gnome/Ubuntu focused, uses gsettings)
func (m *Manager) setLinuxProxy(addr string) error {
	u, err := url.Parse(addr)
	if err != nil {
		return err
	}
	host := u.Hostname()
	port := u.Port()
	if port == "" {
		port = "8080"
	}

	cmd := exec.Command("gsettings", "set", "org.gnome.system.proxy", "mode", "manual")
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("gsettings", "set", "org.gnome.system.proxy.http", "host", host)
	cmd.Run()
	cmd = exec.Command("gsettings", "set", "org.gnome.system.proxy.http", "port", port)
	cmd.Run()

	cmd = exec.Command("gsettings", "set", "org.gnome.system.proxy.https", "host", host)
	cmd.Run()
	cmd = exec.Command("gsettings", "set", "org.gnome.system.proxy.https", "port", port)
	cmd.Run()

	return nil
}

func (m *Manager) restoreLinuxProxy() error {
	cmd := exec.Command("gsettings", "set", "org.gnome.system.proxy", "mode", "none")
	return cmd.Run()
}
