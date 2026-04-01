package chain

import (
"context"
"fmt"
"net"
"sync"
"time"

"chainify/internal/config"
"chainify/internal/proxy"
)

// ChainNode represents a node in the proxy chain with status
type ChainNode struct {
Node      config.Node
Proxy     proxy.Proxy
Status    NodeStatus
LastCheck time.Time
FailCount int
SkipUntil time.Time // Time until which this node should be skipped
}

// NodeStatus represents the current status of a chain node
type NodeStatus string

const (
StatusHealthy   NodeStatus = "healthy"
StatusUnhealthy NodeStatus = "unhealthy"
StatusSkipped   NodeStatus = "skipped"
StatusUnknown   NodeStatus = "unknown"
)

// ProxyChain manages a chain of proxies with automatic failover
type ProxyChain struct {
ID           string
Name         string
Nodes        []*ChainNode
CurrentIndex int
mu           sync.RWMutex
bypassMode   bool
onFailover   func(oldIndex, newIndex int)
}

// ChainManager manages multiple proxy chains
type ChainManager struct {
chains    map[string]*ProxyChain
configMgr *config.ConfigManager
mu        sync.RWMutex
stopChan  chan struct{}
}

// NewChainNode creates a new chain node from a config node
func NewChainNode(node config.Node) (*ChainNode, error) {
p, err := proxy.NewProxy(node)
if err != nil {
return nil, err
}

return &ChainNode{
Node:      node,
Proxy:     p,
Status:    StatusUnknown,
FailCount: 0,
}, nil
}

// NewProxyChain creates a new proxy chain from configuration
func NewProxyChain(chainConfig config.ChainConfig, nodes []config.Node) (*ProxyChain, error) {
pc := &ProxyChain{
ID:           chainConfig.ID,
Name:         chainConfig.Name,
Nodes:        make([]*ChainNode, 0),
CurrentIndex: 0,
bypassMode:   true,
}

nodeMap := make(map[string]config.Node)
for _, n := range nodes {
nodeMap[n.ID] = n
}

for _, nodeID := range chainConfig.NodeIDs {
if node, exists := nodeMap[nodeID]; exists && node.Enabled {
chainNode, err := NewChainNode(node)
if err != nil {
continue // Skip nodes that can't be created
}
pc.Nodes = append(pc.Nodes, chainNode)
}
}

if len(pc.Nodes) == 0 {
return nil, fmt.Errorf("no valid nodes in chain")
}

return pc, nil
}

// SetBypassMode enables or disables automatic bypass of failed nodes
func (pc *ProxyChain) SetBypassMode(enabled bool) {
pc.mu.Lock()
defer pc.mu.Unlock()
pc.bypassMode = enabled
}

// SetOnFailover sets the callback function for failover events
func (pc *ProxyChain) SetOnFailover(callback func(oldIndex, newIndex int)) {
pc.mu.Lock()
defer pc.mu.Unlock()
pc.onFailover = callback
}

// GetCurrentNode returns the current active node in the chain
func (pc *ProxyChain) GetCurrentNode() *ChainNode {
pc.mu.RLock()
defer pc.mu.RUnlock()

if len(pc.Nodes) == 0 {
return nil
}

idx := pc.CurrentIndex % len(pc.Nodes)
return pc.Nodes[idx]
}

// GetNextNode advances to the next node in the chain
func (pc *ProxyChain) GetNextNode() *ChainNode {
pc.mu.Lock()
defer pc.mu.Unlock()

if len(pc.Nodes) == 0 {
return nil
}

oldIndex := pc.CurrentIndex
pc.CurrentIndex = (pc.CurrentIndex + 1) % len(pc.Nodes)

if pc.onFailover != nil {
go pc.onFailover(oldIndex, pc.CurrentIndex)
}

return pc.Nodes[pc.CurrentIndex]
}

// BypassCurrentNode marks the current node as skipped and moves to next
func (pc *ProxyChain) BypassCurrentNode() bool {
pc.mu.Lock()
defer pc.mu.Unlock()

if !pc.bypassMode || len(pc.Nodes) == 0 {
return false
}

currentNode := pc.Nodes[pc.CurrentIndex]
currentNode.Status = StatusSkipped
currentNode.SkipUntil = time.Now().Add(5 * time.Minute) // Skip for 5 minutes
currentNode.FailCount++

oldIndex := pc.CurrentIndex
pc.CurrentIndex = (pc.CurrentIndex + 1) % len(pc.Nodes)

if pc.onFailover != nil {
go pc.onFailover(oldIndex, pc.CurrentIndex)
}

return true
}

// TryConnect attempts to connect through the chain with automatic failover
func (pc *ProxyChain) TryConnect(ctx context.Context, destAddr string) (net.Conn, error) {
pc.mu.RLock()
nodesCopy := make([]*ChainNode, len(pc.Nodes))
copy(nodesCopy, pc.Nodes)
startIndex := pc.CurrentIndex
pc.mu.RUnlock()

var lastErr error
attempted := 0
maxAttempts := len(nodesCopy)

for attempted < maxAttempts {
idx := (startIndex + attempted) % len(nodesCopy)
node := nodesCopy[idx]

// Check if node should be skipped
if node.Status == StatusSkipped && time.Now().Before(node.SkipUntil) {
attempted++
continue
}

// Try to connect through this node
conn, err := pc.connectThroughNode(ctx, node, destAddr)
if err == nil {
// Success - update node status
pc.mu.Lock()
node.Status = StatusHealthy
node.LastCheck = time.Now()
node.FailCount = 0
pc.CurrentIndex = idx
pc.mu.Unlock()
return conn, nil
}

lastErr = err
node.FailCount++

// If bypass mode is enabled, mark node as unhealthy and try next
if pc.bypassMode {
pc.mu.Lock()
node.Status = StatusUnhealthy
if node.FailCount >= 3 {
node.Status = StatusSkipped
node.SkipUntil = time.Now().Add(5 * time.Minute)
}
pc.mu.Unlock()
}

attempted++
}

return nil, fmt.Errorf("all nodes in chain failed: %w", lastErr)
}

// connectThroughNode attempts a connection through a single node
func (pc *ProxyChain) connectThroughNode(ctx context.Context, node *ChainNode, destAddr string) (net.Conn, error) {
// Create a connection to the destination
destConn, err := net.DialTimeout("tcp", destAddr, 5*time.Second)
if err != nil {
return nil, err
}

// Try to establish proxy connection
err = node.Proxy.Connect(ctx, destConn)
if err != nil {
destConn.Close()
return nil, err
}

return destConn, nil
}

// GetStatus returns the current status of all nodes in the chain
func (pc *ProxyChain) GetStatus() []NodeStatus {
pc.mu.RLock()
defer pc.mu.RUnlock()

statuses := make([]NodeStatus, len(pc.Nodes))
for i, node := range pc.Nodes {
statuses[i] = node.Status
}
return statuses
}

// GetChainInfo returns detailed information about the chain
func (pc *ProxyChain) GetChainInfo() map[string]interface{} {
pc.mu.RLock()
defer pc.mu.RUnlock()

nodes := make([]map[string]interface{}, len(pc.Nodes))
for i, node := range pc.Nodes {
nodes[i] = map[string]interface{}{
"id":        node.Node.ID,
"name":      node.Node.Name,
"protocol":  string(node.Node.Protocol),
"address":   node.Proxy.GetAddress(),
"status":    string(node.Status),
"failCount": node.FailCount,
"isCurrent": i == pc.CurrentIndex,
}
}

return map[string]interface{}{
"id":           pc.ID,
"name":         pc.Name,
"nodes":        nodes,
"currentIndex": pc.CurrentIndex,
"totalNodes":   len(pc.Nodes),
"bypassMode":   pc.bypassMode,
}
}

// NewChainManager creates a new chain manager
func NewChainManager(cfgMgr *config.ConfigManager) (*ChainManager, error) {
cm := &ChainManager{
chains:    make(map[string]*ProxyChain),
configMgr: cfgMgr,
stopChan:  make(chan struct{}),
}

// Load chains from config
cm.loadChainsFromConfig()

return cm, nil
}

// loadChainsFromConfig loads chains from the configuration
func (cm *ChainManager) loadChainsFromConfig() {
cfg := cm.configMgr.GetConfig()

for _, chainCfg := range cfg.Chains {
if !chainCfg.Enabled {
continue
}

chain, err := NewProxyChain(chainCfg, cfg.Nodes)
if err != nil {
continue
}

cm.chains[chain.ID] = chain
}
}

// Start starts the chain manager and health checking
func (cm *ChainManager) Start() error {
// Health checking is now managed externally
return nil
}

// Stop stops the chain manager
func (cm *ChainManager) Stop() {
close(cm.stopChan)
}

// GetChain returns a chain by ID
func (cm *ChainManager) GetChain(chainID string) *ProxyChain {
cm.mu.RLock()
defer cm.mu.RUnlock()
return cm.chains[chainID]
}

// GetAllChains returns all managed chains
func (cm *ChainManager) GetAllChains() []*ProxyChain {
cm.mu.RLock()
defer cm.mu.RUnlock()

chains := make([]*ProxyChain, 0, len(cm.chains))
for _, chain := range cm.chains {
chains = append(chains, chain)
}
return chains
}

// AddChain adds a new chain to the manager
func (cm *ChainManager) AddChain(chainConfig config.ChainConfig) error {
cm.mu.Lock()
defer cm.mu.Unlock()

cfg := cm.configMgr.GetConfig()
chain, err := NewProxyChain(chainConfig, cfg.Nodes)
if err != nil {
return err
}

cm.chains[chain.ID] = chain
return nil
}

// RemoveChain removes a chain from the manager
func (cm *ChainManager) RemoveChain(chainID string) error {
cm.mu.Lock()
defer cm.mu.Unlock()

if _, exists := cm.chains[chainID]; !exists {
return fmt.Errorf("chain not found: %s", chainID)
}

delete(cm.chains, chainID)
return nil
}

// ReloadChains reloads all chains from configuration
func (cm *ChainManager) ReloadChains() {
cm.mu.Lock()
defer cm.mu.Unlock()

cm.chains = make(map[string]*ProxyChain)
cm.loadChainsFromConfig()
}

// GetActiveChain returns the first enabled chain
func (cm *ChainManager) GetActiveChain() *ProxyChain {
cm.mu.RLock()
defer cm.mu.RUnlock()

for _, chain := range cm.chains {
return chain
}
return nil
}
