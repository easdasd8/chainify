package proxy

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"chainify/internal/config"
)

// Proxy represents a proxy connection handler
type Proxy interface {
	Connect(ctx context.Context, conn net.Conn) error
	GetType() config.ProxyProtocol
	GetAddress() string
}

// BaseProxy contains common proxy fields
type BaseProxy struct {
	Node     config.Node
	Timeout  time.Duration
}

// GetAddress returns the proxy address
func (p *BaseProxy) GetAddress() string {
	return fmt.Sprintf("%s:%d", p.Node.Host, p.Node.Port)
}

// StandaloneServer allows a single proxy to act as a local server
type StandaloneServer struct {
	listener net.Listener
	server   *http.Server
	node     config.Node
	running  bool
}

// GetAddress returns the proxy address for standalone server
func (s *StandaloneServer) GetAddress() string {
	return fmt.Sprintf("%s:%d", s.node.Host, s.node.Port)
}

// NewStandaloneServer creates a new standalone proxy server for a single node
func NewStandaloneServer(node config.Node) *StandaloneServer {
	return &StandaloneServer{
		node: node,
	}
}

// Start begins listening for connections on the specified port
func (s *StandaloneServer) Start(port int) error {
	addr := fmt.Sprintf(":%d", port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	s.listener = listener
	s.running = true

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.handleRequest(w, r)
	})

	s.server = &http.Server{
		Addr:    addr,
		Handler: handler,
	}

	go func() {
		if err := s.server.Serve(listener); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Standalone server error: %v\n", err)
		}
	}()

	return nil
}

// Stop shuts down the standalone server
func (s *StandaloneServer) Stop() error {
	if s.server != nil {
		s.running = false
		return s.server.Shutdown(context.Background())
	}
	return nil
}

// IsRunning returns whether the server is currently running
func (s *StandaloneServer) IsRunning() bool {
	return s.running
}

func (s *StandaloneServer) handleRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		s.handleTunneling(w, r)
	} else {
		s.handleHTTP(w, r)
	}
}

func (s *StandaloneServer) handleTunneling(w http.ResponseWriter, r *http.Request) {
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer clientConn.Close()

	proxyConn, err := net.Dial("tcp", s.GetAddress())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer proxyConn.Close()

	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	go io.Copy(proxyConn, clientConn)
	io.Copy(clientConn, proxyConn)
}

func (s *StandaloneServer) handleHTTP(w http.ResponseWriter, r *http.Request) {
	proxyURL := &url.URL{
		Scheme: "http",
		Host:   s.GetAddress(),
	}

	if s.node.Username != "" {
		proxyURL.User = url.UserPassword(s.node.Username, s.node.Password)
	}

	transport := &http.Transport{
		Proxy:                 http.ProxyURL(proxyURL),
		TLSHandshakeTimeout:   10 * time.Second,
		DisableKeepAlives:     true,
		ExpectContinueTimeout: 1 * time.Second,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}

	resp, err := client.Do(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// HTTPProxy handles HTTP/HTTPS proxy connections
type HTTPProxy struct {
	BaseProxy
	Username string
	Password string
}

// NewHTTPProxy creates a new HTTP proxy handler
func NewHTTPProxy(node config.Node) *HTTPProxy {
	return &HTTPProxy{
		BaseProxy: BaseProxy{
			Node:    node,
			Timeout: 10 * time.Second,
		},
		Username: node.Username,
		Password: node.Password,
	}
}

// GetType returns the proxy type
func (p *HTTPProxy) GetType() config.ProxyProtocol {
	return p.Node.Protocol
}

// Connect establishes a connection through the HTTP proxy
func (p *HTTPProxy) Connect(ctx context.Context, conn net.Conn) error {
	proxyURL := &url.URL{
		Scheme: "http",
		Host:   p.GetAddress(),
	}

	if p.Username != "" {
		proxyURL.User = url.UserPassword(p.Username, p.Password)
	}

	transport := &http.Transport{
		Proxy:           http.ProxyURL(proxyURL),
		TLSHandshakeTimeout: p.Timeout,
		DisableKeepAlives: true,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   p.Timeout,
	}

	// Test connection
	req, err := http.NewRequestWithContext(ctx, "GET", "http://www.google.com", nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

// SOCKS5Proxy handles SOCKS5 proxy connections
type SOCKS5Proxy struct {
	BaseProxy
	Username string
	Password string
}

// NewSOCKS5Proxy creates a new SOCKS5 proxy handler
func NewSOCKS5Proxy(node config.Node) *SOCKS5Proxy {
	return &SOCKS5Proxy{
		BaseProxy: BaseProxy{
			Node:    node,
			Timeout: 10 * time.Second,
		},
		Username: node.Username,
		Password: node.Password,
	}
}

// GetType returns the proxy type
func (p *SOCKS5Proxy) GetType() config.ProxyProtocol {
	return p.Node.Protocol
}

// Connect establishes a connection through the SOCKS5 proxy
func (p *SOCKS5Proxy) Connect(ctx context.Context, conn net.Conn) error {
	dialer := &net.Dialer{
		Timeout:   p.Timeout,
		KeepAlive: 30 * time.Second,
	}

	var proxyDial *net.Dialer
	if p.Username != "" && p.Password != "" {
		// With authentication would need external library like golang.org/x/net/proxy
		proxyDial = &net.Dialer{}
	} else {
		proxyDial = dialer
	}

	// Connect to proxy server
	proxyConn, err := proxyDial.DialContext(ctx, "tcp", p.GetAddress())
	if err != nil {
		return err
	}
	defer proxyConn.Close()

	// Send SOCKS5 handshake
	handshake := []byte{0x05, 0x01, 0x00} // Version 5, 1 auth method, no auth
	if _, err := proxyConn.Write(handshake); err != nil {
		return err
	}

	response := make([]byte, 2)
	if _, err := proxyConn.Read(response); err != nil {
		return err
	}

	if response[0] != 0x05 || response[1] != 0x00 {
		return fmt.Errorf("SOCKS5 handshake failed")
	}

	return nil
}

// SOCKS4Proxy handles SOCKS4 proxy connections
type SOCKS4Proxy struct {
	BaseProxy
}

// NewSOCKS4Proxy creates a new SOCKS4 proxy handler
func NewSOCKS4Proxy(node config.Node) *SOCKS4Proxy {
	return &SOCKS4Proxy{
		BaseProxy: BaseProxy{
			Node:    node,
			Timeout: 10 * time.Second,
		},
	}
}

// GetType returns the proxy type
func (p *SOCKS4Proxy) GetType() config.ProxyProtocol {
	return p.Node.Protocol
}

// Connect establishes a connection through the SOCKS4 proxy
func (p *SOCKS4Proxy) Connect(ctx context.Context, conn net.Conn) error {
	// Connect to proxy server
	proxyConn, err := net.DialTimeout("tcp", p.GetAddress(), p.Timeout)
	if err != nil {
		return err
	}
	defer proxyConn.Close()

	// Parse destination host and port from conn
	_, destPortStr, err := net.SplitHostPort(conn.RemoteAddr().String())
	if err != nil {
		return err
	}
	destPort, _ := strconv.Atoi(destPortStr)

	// Build SOCKS4 request
	request := make([]byte, 0)
	request = append(request, 0x04) // Version 4
	request = append(request, 0x01) // CONNECT command
	request = append(request, byte(destPort>>8), byte(destPort&0xFF)) // Port
	
	// Destination IP (using dummy IP for SOCKS4)
	request = append(request, 0x00, 0x00, 0x00, 0x01)
	
	// User ID (null-terminated)
	request = append(request, []byte("chainify")...)
	request = append(request, 0x00)

	if _, err := proxyConn.Write(request); err != nil {
		return err
	}

	// Read response
	response := make([]byte, 8)
	if _, err := proxyConn.Read(response); err != nil {
		return err
	}

	if response[1] != 0x5A { // Request granted
		return fmt.Errorf("SOCKS4 connection refused")
	}

	return nil
}

// VLESSProxy handles VLESS protocol connections
type VLESSProxy struct {
	BaseProxy
	UUID string
	Path string
	SNI  string
}

// NewVLESSProxy creates a new VLESS proxy handler
func NewVLESSProxy(node config.Node) *VLESSProxy {
	return &VLESSProxy{
		BaseProxy: BaseProxy{
			Node:    node,
			Timeout: 10 * time.Second,
		},
		UUID: node.UUID,
		Path: node.Path,
		SNI:  node.SNI,
	}
}

// GetType returns the proxy type
func (p *VLESSProxy) GetType() config.ProxyProtocol {
	return p.Node.Protocol
}

// Connect establishes a connection through the VLESS proxy
func (p *VLESSProxy) Connect(ctx context.Context, conn net.Conn) error {
	// VLESS implementation would require specific protocol handling
	// This is a simplified version - full implementation needs XTLS/VLESS libraries
	
	address := p.GetAddress()
	if p.SNI != "" {
		address = p.SNI + ":" + strconv.Itoa(p.Node.Port)
	}

	dialer := &net.Dialer{
		Timeout:   p.Timeout,
		KeepAlive: 30 * time.Second,
	}

	tlsConn, err := tls.DialWithDialer(dialer, "tcp", address, &tls.Config{
		ServerName: p.SNI,
	})
	if err != nil {
		return err
	}
	defer tlsConn.Close()

	// VLESS header would be written here in full implementation
	return nil
}

// VMessProxy handles VMess protocol connections
type VMessProxy struct {
	BaseProxy
	UUID string
	Path string
	SNI  string
}

// NewVMessProxy creates a new VMess proxy handler
func NewVMessProxy(node config.Node) *VMessProxy {
	return &VMessProxy{
		BaseProxy: BaseProxy{
			Node:    node,
			Timeout: 10 * time.Second,
		},
		UUID: node.UUID,
		Path: node.Path,
		SNI:  node.SNI,
	}
}

// GetType returns the proxy type
func (p *VMessProxy) GetType() config.ProxyProtocol {
	return p.Node.Protocol
}

// Connect establishes a connection through the VMess proxy
func (p *VMessProxy) Connect(ctx context.Context, conn net.Conn) error {
	// VMess implementation would require specific protocol handling
	// This is a simplified version - full implementation needs VMess libraries
	
	address := p.GetAddress()
	if p.SNI != "" {
		address = p.SNI + ":" + strconv.Itoa(p.Node.Port)
	}

	dialer := &net.Dialer{
		Timeout:   p.Timeout,
		KeepAlive: 30 * time.Second,
	}

	tlsConn, err := tls.DialWithDialer(dialer, "tcp", address, &tls.Config{
		ServerName: p.SNI,
	})
	if err != nil {
		return err
	}
	defer tlsConn.Close()

	// VMess header would be written here in full implementation
	return nil
}

// RealityProxy handles Reality protocol connections
type RealityProxy struct {
	BaseProxy
	UUID string
	Path string
	SNI  string
}

// NewRealityProxy creates a new Reality proxy handler
func NewRealityProxy(node config.Node) *RealityProxy {
	return &RealityProxy{
		BaseProxy: BaseProxy{
			Node:    node,
			Timeout: 10 * time.Second,
		},
		UUID: node.UUID,
		Path: node.Path,
		SNI:  node.SNI,
	}
}

// GetType returns the proxy type
func (p *RealityProxy) GetType() config.ProxyProtocol {
	return p.Node.Protocol
}

// Connect establishes a connection through the Reality proxy
func (p *RealityProxy) Connect(ctx context.Context, conn net.Conn) error {
	// Reality protocol implementation requires XTLS and specific handling
	// This is a placeholder - full implementation needs Reality/Xray libraries
	
	address := p.GetAddress()
	if p.SNI != "" {
		address = p.SNI + ":" + strconv.Itoa(p.Node.Port)
	}

	dialer := &net.Dialer{
		Timeout:   p.Timeout,
		KeepAlive: 30 * time.Second,
	}

	tlsConn, err := tls.DialWithDialer(dialer, "tcp", address, &tls.Config{
		ServerName: p.SNI,
	})
	if err != nil {
		return err
	}
	defer tlsConn.Close()

	return nil
}

// TrojanProxy handles Trojan protocol connections
type TrojanProxy struct {
	BaseProxy
	Password string
	SNI      string
}

// NewTrojanProxy creates a new Trojan proxy handler
func NewTrojanProxy(node config.Node) *TrojanProxy {
	return &TrojanProxy{
		BaseProxy: BaseProxy{
			Node:    node,
			Timeout: 10 * time.Second,
		},
		Password: node.Password,
		SNI:      node.SNI,
	}
}

// GetType returns the proxy type
func (p *TrojanProxy) GetType() config.ProxyProtocol {
	return p.Node.Protocol
}

// Connect establishes a connection through the Trojan proxy
func (p *TrojanProxy) Connect(ctx context.Context, conn net.Conn) error {
	address := p.GetAddress()
	if p.SNI != "" {
		address = p.SNI + ":" + strconv.Itoa(p.Node.Port)
	}

	dialer := &net.Dialer{
		Timeout:   p.Timeout,
		KeepAlive: 30 * time.Second,
	}

	tlsConn, err := tls.DialWithDialer(dialer, "tcp", address, &tls.Config{
		ServerName: p.SNI,
	})
	if err != nil {
		return err
	}
	defer tlsConn.Close()

	// Trojan password + CRLF would be sent here in full implementation
	return nil
}

// NewProxy creates a proxy handler based on the node configuration
func NewProxy(node config.Node) (Proxy, error) {
	switch node.Protocol {
	case config.ProtocolHTTP, config.ProtocolHTTPS:
		return NewHTTPProxy(node), nil
	case config.ProtocolSOCKS5:
		return NewSOCKS5Proxy(node), nil
	case config.ProtocolSOCKS4:
		return NewSOCKS4Proxy(node), nil
	case config.ProtocolVLESS:
		return NewVLESSProxy(node), nil
	case config.ProtocolVMess:
		return NewVMessProxy(node), nil
	case config.ProtocolReality:
		return NewRealityProxy(node), nil
	case config.ProtocolTrojan:
		return NewTrojanProxy(node), nil
	default:
		return nil, fmt.Errorf("unsupported proxy protocol: %s", node.Protocol)
	}
}
