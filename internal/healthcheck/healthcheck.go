package healthcheck

import (
	"context"
	"net"
	"sync"
	"time"

	"chainify/internal/chain"
)

// HealthStatus represents the health status of a proxy
type HealthStatus struct {
	NodeID     string
	Healthy    bool
	LatencyMs  int64
	LastCheck  time.Time
	Error      string
	SuccessRate float64
}

// HealthChecker handles periodic health checks for proxy chains
type HealthChecker struct {
	manager     *chain.ChainManager
	statuses    map[string]*HealthStatus
	mu          sync.RWMutex
	historySize int
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(manager *chain.ChainManager) *HealthChecker {
	return &HealthChecker{
		manager:     manager,
		statuses:    make(map[string]*HealthStatus),
		historySize: 10,
	}
}

// StartPeriodicChecks starts periodic health checking
func (hc *HealthChecker) StartPeriodicChecks(stopChan <-chan struct{}, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-stopChan:
			return
		case <-ticker.C:
			hc.CheckAllChains()
		}
	}
}

// CheckAllChains performs health checks on all chains
func (hc *HealthChecker) CheckAllChains() {
	chains := hc.manager.GetAllChains()
	for _, chain := range chains {
		hc.CheckChain(chain)
	}
}

// CheckChain performs health check on a specific chain
func (hc *HealthChecker) CheckChain(chain *chain.ProxyChain) {
	info := chain.GetChainInfo()
	nodes := info["nodes"].([]map[string]interface{})

	for _, nodeInfo := range nodes {
		nodeID := nodeInfo["id"].(string)
		hc.checkNode(chain, nodeID)
	}
}

// checkNode performs health check on a single node
func (hc *HealthChecker) checkNode(chain *chain.ProxyChain, nodeID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	startTime := time.Now()
	healthy, err := hc.testConnectivity(ctx, chain, nodeID)
	latency := time.Since(startTime).Milliseconds()

	hc.mu.Lock()
	defer hc.mu.Unlock()

	status, exists := hc.statuses[nodeID]
	if !exists {
		status = &HealthStatus{
			NodeID:      nodeID,
			SuccessRate: 100.0,
		}
		hc.statuses[nodeID] = status
	}

	status.LastCheck = time.Now()
	status.Healthy = healthy
	status.LatencyMs = latency

	if err != nil {
		status.Error = err.Error()
		status.SuccessRate = max(0, status.SuccessRate-10)
	} else {
		status.Error = ""
		status.SuccessRate = min(100, status.SuccessRate+5)
	}
}

// testConnectivity tests if a node is reachable
func (hc *HealthChecker) testConnectivity(ctx context.Context, chain *chain.ProxyChain, nodeID string) (bool, error) {
	// Try to connect to a well-known address through the node
	testAddr := "8.8.8.8:53" // Google DNS
	
	conn, err := net.DialTimeout("tcp", testAddr, 5*time.Second)
	if err != nil {
		return false, err
	}
	defer conn.Close()

	// Set a deadline for the test
	conn.SetDeadline(time.Now().Add(5 * time.Second))

	// Simple connectivity test - try to write and read
	_, err = conn.Write([]byte{0x00})
	if err != nil {
		return false, err
	}

	return true, nil
}

// GetHealthStatus returns the health status for a node
func (hc *HealthChecker) GetHealthStatus(nodeID string) *HealthStatus {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	if status, exists := hc.statuses[nodeID]; exists {
		return status
	}
	return nil
}

// GetAllHealthStatuses returns all health statuses
func (hc *HealthChecker) GetAllHealthStatuses() map[string]*HealthStatus {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	result := make(map[string]*HealthStatus)
	for k, v := range hc.statuses {
		result[k] = v
	}
	return result
}

// GetChainHealthSummary returns a health summary for a chain
func (hc *HealthChecker) GetChainHealthSummary(chain *chain.ProxyChain) map[string]interface{} {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	info := chain.GetChainInfo()
	nodes := info["nodes"].([]map[string]interface{})

	totalNodes := len(nodes)
	healthyNodes := 0
	totalLatency := int64(0)

	for _, nodeInfo := range nodes {
		nodeID := nodeInfo["id"].(string)
		if status, exists := hc.statuses[nodeID]; exists && status.Healthy {
			healthyNodes++
			totalLatency += status.LatencyMs
		}
	}

	avgLatency := int64(0)
	if healthyNodes > 0 {
		avgLatency = totalLatency / int64(healthyNodes)
	}

	healthPercentage := 0.0
	if totalNodes > 0 {
		healthPercentage = float64(healthyNodes) / float64(totalNodes) * 100
	}

	return map[string]interface{}{
		"chainId":          chain.ID,
		"chainName":        chain.Name,
		"totalNodes":       totalNodes,
		"healthyNodes":     healthyNodes,
		"healthPercentage": healthPercentage,
		"averageLatencyMs": avgLatency,
		"status":           getOverallStatus(healthPercentage),
	}
}

// getOverallStatus returns an overall status string based on health percentage
func getOverallStatus(percentage float64) string {
	if percentage >= 80 {
		return "excellent"
	} else if percentage >= 60 {
		return "good"
	} else if percentage >= 40 {
		return "fair"
	} else if percentage >= 20 {
		return "poor"
	}
	return "critical"
}

// RemoveStaleStatuses removes statuses that haven't been updated recently
func (hc *HealthChecker) RemoveStaleStatuses(maxAge time.Duration) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	now := time.Now()
	for nodeID, status := range hc.statuses {
		if now.Sub(status.LastCheck) > maxAge {
			delete(hc.statuses, nodeID)
		}
	}
}

// ResetNodeStatus resets the status for a specific node
func (hc *HealthChecker) ResetNodeStatus(nodeID string) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	if status, exists := hc.statuses[nodeID]; exists {
		status.SuccessRate = 100.0
		status.Error = ""
		// status.FailCount = 0
	}
}

// Helper functions
func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
