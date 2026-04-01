// Chainify Frontend Application
// This file handles all frontend interactions with the Go backend via Wails

let nodes = [];
let chains = [];
let currentView = 'dashboard';

// Initialize the application
document.addEventListener('DOMContentLoaded', async () => {
    await loadInitialData();
    setupEventListeners();
    startPeriodicUpdates();
});

// Load initial data from backend
async function loadInitialData() {
    try {
        // Get app version
        if (window.backend && window.backend.App) {
            const version = await window.backend.App.GetAppVersion();
            document.getElementById('app-version').textContent = version;
            
            // Load nodes
            nodes = await window.backend.App.GetNodes();
            renderNodesTable();
            updateStats();
            
            // Load chains
            chains = await window.backend.App.GetChains();
            renderChainList();
            renderChainsView();
            
            // Load operation mode
            const mode = await window.backend.App.GetOperationMode();
            document.getElementById('operation-mode').textContent = capitalizeFirst(mode);
            updateOperationModeRadio(mode);
            
            // Update Tor status
            updateTorStatus();
        }
    } catch (error) {
        console.error('Error loading initial data:', error);
    }
}

// Setup event listeners
function setupEventListeners() {
    // Navigation
    document.querySelectorAll('.nav-item').forEach(item => {
        item.addEventListener('click', (e) => {
            e.preventDefault();
            const view = item.dataset.view;
            switchView(view);
        });
    });

    // Add Node button
    document.getElementById('btn-add-node').addEventListener('click', () => {
        openNodeModal();
    });

    // Node form submit
    document.getElementById('node-form').addEventListener('submit', handleNodeSubmit);

    // Modal close buttons
    document.querySelectorAll('.modal-close').forEach(btn => {
        btn.addEventListener('click', () => {
            document.getElementById('node-modal').classList.remove('active');
        });
    });

    // Run health check
    document.getElementById('btn-run-healthcheck').addEventListener('click', runHealthCheck);

    // Tor controls
    document.getElementById('btn-start-tor').addEventListener('click', startTor);
    document.getElementById('btn-stop-tor').addEventListener('click', stopTor);
    document.getElementById('btn-new-identity').addEventListener('click', newIdentity);

    // Config buttons
    document.getElementById('btn-save-config').addEventListener('click', saveConfig);
    document.getElementById('btn-reload-config').addEventListener('click', reloadConfig);

    // Operation mode change
    document.querySelectorAll('input[name="operation-mode"]').forEach(radio => {
        radio.addEventListener('change', async (e) => {
            if (window.backend && window.backend.App) {
                await window.backend.App.SetOperationMode(e.target.value);
                document.getElementById('operation-mode').textContent = capitalizeFirst(e.target.value);
            }
        });
    });
}

// Switch between views
function switchView(viewName) {
    currentView = viewName;
    
    // Update nav items
    document.querySelectorAll('.nav-item').forEach(item => {
        item.classList.toggle('active', item.dataset.view === viewName);
    });
    
    // Update views
    document.querySelectorAll('.view').forEach(view => {
        view.classList.toggle('active', view.id === `view-${viewName}`);
    });
    
    // Refresh data based on view
    if (viewName === 'dashboard') {
        updateDashboard();
    } else if (viewName === 'nodes') {
        renderNodesTable();
    } else if (viewName === 'chains') {
        renderChainsView();
    } else if (viewName === 'tor') {
        updateTorStatus();
    }
}

// Render nodes table
function renderNodesTable() {
    const tbody = document.getElementById('nodes-table-body');
    if (!tbody) return;
    
    if (nodes.length === 0) {
        tbody.innerHTML = '<tr><td colspan="5" style="text-align:center;color:var(--text-muted);">No proxy nodes configured</td></tr>';
        return;
    }
    
    tbody.innerHTML = nodes.map(node => `
        <tr>
            <td>${escapeHtml(node.name)}</td>
            <td><span class="status-badge">${escapeHtml(node.protocol)}</span></td>
            <td>${escapeHtml(node.host)}:${node.port}</td>
            <td>
                <span class="status-badge ${node.enabled ? 'healthy' : 'unhealthy'}">
                    ${node.enabled ? 'Enabled' : 'Disabled'}
                </span>
            </td>
            <td>
                <button class="action-btn" onclick="toggleNode('${node.id}')">
                    ${node.enabled ? 'Disable' : 'Enable'}
                </button>
                <button class="action-btn" onclick="editNode('${node.id}')">Edit</button>
                <button class="action-btn delete" onclick="deleteNode('${node.id}')">Delete</button>
            </td>
        </tr>
    `).join('');
    
    updateStats();
}

// Update statistics
function updateStats() {
    document.getElementById('total-nodes').textContent = nodes.length;
    document.getElementById('healthy-nodes').textContent = nodes.filter(n => n.enabled).length;
    document.getElementById('total-chains').textContent = chains.length;
}

// Open node modal for adding/editing
function openNodeModal(nodeId = null) {
    const modal = document.getElementById('node-modal');
    const form = document.getElementById('node-form');
    const title = document.getElementById('node-modal-title');
    
    form.reset();
    document.getElementById('node-id').value = '';
    
    if (nodeId) {
        const node = nodes.find(n => n.id === nodeId);
        if (node) {
            title.textContent = 'Edit Proxy Node';
            document.getElementById('node-id').value = node.id;
            document.getElementById('node-name').value = node.name;
            document.getElementById('node-protocol').value = node.protocol;
            document.getElementById('node-host').value = node.host;
            document.getElementById('node-port').value = node.port;
            document.getElementById('node-username').value = node.username || '';
            document.getElementById('node-password').value = node.password || '';
            document.getElementById('node-uuid').value = node.uuid || '';
            document.getElementById('node-sni').value = node.sni || '';
        }
    } else {
        title.textContent = 'Add Proxy Node';
    }
    
    modal.classList.add('active');
}

// Handle node form submission
async function handleNodeSubmit(e) {
    e.preventDefault();
    
    if (!window.backend || !window.backend.App) return;
    
    const nodeId = document.getElementById('node-id').value;
    const node = {
        id: nodeId || generateUUID(),
        name: document.getElementById('node-name').value,
        protocol: document.getElementById('node-protocol').value,
        host: document.getElementById('node-host').value,
        port: parseInt(document.getElementById('node-port').value),
        username: document.getElementById('node-username').value,
        password: document.getElementById('node-password').value,
        uuid: document.getElementById('node-uuid').value,
        sni: document.getElementById('node-sni').value,
        enabled: true
    };
    
    try {
        if (nodeId) {
            await window.backend.App.UpdateNode(node);
        } else {
            await window.backend.App.AddNode(node);
        }
        
        // Reload nodes
        nodes = await window.backend.App.GetNodes();
        renderNodesTable();
        
        // Close modal
        document.getElementById('node-modal').classList.remove('active');
    } catch (error) {
        console.error('Error saving node:', error);
        alert('Error saving node: ' + error.message);
    }
}

// Toggle node enabled state
async function toggleNode(nodeId) {
    if (!window.backend || !window.backend.App) return;
    
    try {
        await window.backend.App.ToggleNodeEnabled(nodeId);
        nodes = await window.backend.App.GetNodes();
        renderNodesTable();
    } catch (error) {
        console.error('Error toggling node:', error);
    }
}

// Edit node
function editNode(nodeId) {
    openNodeModal(nodeId);
}

// Delete node
async function deleteNode(nodeId) {
    if (!confirm('Are you sure you want to delete this node?')) return;
    
    if (!window.backend || !window.backend.App) return;
    
    try {
        await window.backend.App.RemoveNode(nodeId);
        nodes = await window.backend.App.GetNodes();
        renderNodesTable();
    } catch (error) {
        console.error('Error deleting node:', error);
    }
}

// Render chain list in dashboard
function renderChainList() {
    const chainList = document.getElementById('chain-list');
    if (!chainList) return;
    
    if (chains.length === 0) {
        chainList.innerHTML = '<p style="color:var(--text-muted);text-align:center;">No chains configured</p>';
        return;
    }
    
    chainList.innerHTML = chains.map(chain => `
        <div class="chain-item">
            <div>
                <div class="chain-name">${escapeHtml(chain.name)}</div>
                <div class="chain-nodes">${chain.node_ids.length} nodes</div>
            </div>
            <span class="status-badge ${chain.enabled ? 'healthy' : 'unhealthy'}">
                ${chain.enabled ? 'Active' : 'Inactive'}
            </span>
        </div>
    `).join('');
}

// Render chains view
function renderChainsView() {
    const chainsList = document.getElementById('chains-list');
    if (!chainsList) return;
    
    if (chains.length === 0) {
        chainsList.innerHTML = '<div class="card"><p style="color:var(--text-muted);text-align:center;">No proxy chains configured. Create a chain to route traffic through multiple proxies.</p></div>';
        return;
    }
    
    chainsList.innerHTML = chains.map(chain => {
        const chainNodes = chain.node_ids.map(id => {
            const node = nodes.find(n => n.id === id);
            return node ? node.name : 'Unknown';
        });
        
        return `
            <div class="chain-card">
                <div class="chain-card-header">
                    <h3 class="chain-card-title">${escapeHtml(chain.name)}</h3>
                    <span class="status-badge ${chain.enabled ? 'healthy' : 'unhealthy'}">
                        ${chain.enabled ? 'Enabled' : 'Disabled'}
                    </span>
                </div>
                <div class="chain-nodes-visual">
                    ${chainNodes.map((name, i) => `
                        <span class="chain-node-badge">${i + 1}. ${escapeHtml(name)}</span>
                        ${i < chainNodes.length - 1 ? '<span style="color:var(--accent-green);">→</span>' : ''}
                    `).join('')}
                </div>
            </div>
        `;
    }).join('');
}

// Update dashboard
async function updateDashboard() {
    if (!window.backend || !window.backend.App) return;
    
    try {
        // Update chain statuses
        const chainStatuses = await window.backend.App.GetAllChainStatuses();
        updateChainVisualization(chainStatuses);
        
        // Update health summary
        const healthSummary = await window.backend.App.GetHealthSummary();
        updateHealthSummary(healthSummary);
        
        // Update stats
        updateStats();
    } catch (error) {
        console.error('Error updating dashboard:', error);
    }
}

// Update chain visualization
function updateChainVisualization(chainStatuses) {
    const vizContainer = document.getElementById('chain-visualization');
    if (!vizContainer) return;
    
    if (!chainStatuses || chainStatuses.length === 0) {
        vizContainer.innerHTML = `
            <div class="chain-placeholder">
                <p>No active chains configured</p>
                <p class="hint">Add proxy nodes and create chains to see visualization</p>
            </div>
        `;
        return;
    }
    
    // Show first chain visualization
    const chain = chainStatuses[0];
    if (!chain.nodes || chain.nodes.length === 0) {
        vizContainer.innerHTML = '<div class="chain-placeholder"><p>No nodes in chain</p></div>';
        return;
    }
    
    const vizHtml = `
        <div class="visualization-nodes">
            ${chain.nodes.map((node, i) => `
                <div class="viz-node ${node.isCurrent ? 'current' : ''} ${node.status === 'unhealthy' ? 'unhealthy' : ''}">
                    <span class="viz-node-protocol">${node.protocol}</span>
                    <span class="viz-node-name">${escapeHtml(node.name)}</span>
                    <span class="viz-node-address">${node.address}</span>
                </div>
                ${i < chain.nodes.length - 1 ? '<span class="viz-arrow">→</span>' : ''}
            `).join('')}
        </div>
    `;
    
    vizContainer.innerHTML = vizHtml;
}

// Update health summary
function updateHealthSummary(healthSummary) {
    const summaryContainer = document.getElementById('health-summary');
    if (!summaryContainer) return;
    
    if (!healthSummary || healthSummary.length === 0) {
        summaryContainer.innerHTML = '<p style="color:var(--text-muted);text-align:center;">Run health check to see status</p>';
        return;
    }
    
    summaryContainer.innerHTML = healthSummary.map(summary => `
        <div class="health-item">
            <div>
                <strong>${escapeHtml(summary.chainName)}</strong>
                <div style="font-size:0.75rem;color:var(--text-muted);">
                    ${summary.healthyNodes}/${summary.totalNodes} healthy • ${Math.round(summary.healthPercentage)}%
                </div>
            </div>
            <span class="health-status ${summary.status}">${summary.status}</span>
        </div>
    `).join('');
}

// Run health check
async function runHealthCheck() {
    if (!window.backend || !window.backend.App) return;
    
    const btn = document.getElementById('btn-run-healthcheck');
    btn.textContent = 'Checking...';
    btn.disabled = true;
    
    try {
        await window.backend.App.RunHealthCheck();
        await updateDashboard();
    } catch (error) {
        console.error('Error running health check:', error);
    } finally {
        btn.textContent = 'Run Health Check';
        btn.disabled = false;
    }
}

// Tor functions
async function updateTorStatus() {
    if (!window.backend || !window.backend.App) return;
    
    try {
        const torStatus = await window.backend.App.GetTorStatus();
        const isInstalled = await window.backend.App.IsTorInstalled();
        
        const statusDetails = document.getElementById('tor-status-details');
        document.getElementById('tor-status').textContent = torStatus.state === 'running' ? 'On' : 'Off';
        
        if (!isInstalled) {
            statusDetails.innerHTML = '<p style="color:var(--warning-color);">Tor is not installed. Please install Tor to use this feature.</p>';
            return;
        }
        
        if (torStatus.state === 'running') {
            statusDetails.innerHTML = `
                <p><strong>Status:</strong> Running</p>
                <p><strong>SOCKS Port:</strong> ${torStatus.SOCKSPort}</p>
                <p><strong>Message:</strong> ${torStatus.message}</p>
            `;
        } else {
            statusDetails.innerHTML = '<p>Tor is not running</p>';
        }
    } catch (error) {
        console.error('Error getting Tor status:', error);
    }
}

async function startTor() {
    if (!window.backend || !window.backend.App) return;
    
    try {
        await window.backend.App.StartTor();
        setTimeout(updateTorStatus, 2000);
    } catch (error) {
        alert('Error starting Tor: ' + error.message);
    }
}

async function stopTor() {
    if (!window.backend || !window.backend.App) return;
    
    try {
        await window.backend.App.StopTor();
        updateTorStatus();
    } catch (error) {
        console.error('Error stopping Tor:', error);
    }
}

async function newIdentity() {
    if (!window.backend || !window.backend.App) return;
    
    try {
        await window.backend.App.NewIdentity();
        alert('New Tor identity requested');
    } catch (error) {
        console.error('Error requesting new identity:', error);
    }
}

// Config functions
async function saveConfig() {
    if (!window.backend || !window.backend.App) return;
    
    try {
        await window.backend.App.SaveConfig();
        alert('Configuration saved successfully');
    } catch (error) {
        console.error('Error saving config:', error);
        alert('Error saving configuration: ' + error.message);
    }
}

async function reloadConfig() {
    if (!window.backend || !window.backend.App) return;
    
    try {
        await window.backend.App.ReloadConfig();
        await loadInitialData();
        alert('Configuration reloaded');
    } catch (error) {
        console.error('Error reloading config:', error);
    }
}

// Update operation mode radio buttons
function updateOperationModeRadio(mode) {
    document.querySelectorAll('input[name="operation-mode"]').forEach(radio => {
        radio.checked = radio.value === mode;
    });
}

// Start periodic updates
function startPeriodicUpdates() {
    setInterval(() => {
        if (currentView === 'dashboard') {
            updateDashboard();
        } else if (currentView === 'tor') {
            updateTorStatus();
        }
    }, 5000); // Update every 5 seconds
}

// Utility functions
function escapeHtml(text) {
    if (!text) return '';
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function capitalizeFirst(str) {
    return str.charAt(0).toUpperCase() + str.slice(1);
}

function generateUUID() {
    return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function(c) {
        const r = Math.random() * 16 | 0;
        const v = c === 'x' ? r : (r & 0x3 | 0x8);
        return v.toString(16);
    });
}

// ==================== System Proxy Functions ====================

async function enableSystemProxy() {
    if (!window.backend || !window.backend.App) return;
    try {
        await window.backend.App.EnableSystemProxy();
        updateActiveModesStatus();
        alert('System proxy enabled');
    } catch (error) {
        console.error('Error enabling system proxy:', error);
        alert('Error: ' + error.message);
    }
}

async function disableSystemProxy() {
    if (!window.backend || !window.backend.App) return;
    try {
        await window.backend.App.DisableSystemProxy();
        updateActiveModesStatus();
        alert('System proxy disabled');
    } catch (error) {
        console.error('Error disabling system proxy:', error);
    }
}

async function updateSystemProxyConfig() {
    if (!window.backend || !window.backend.App) return;
    try {
        const host = document.getElementById('system-proxy-host').value;
        const port = parseInt(document.getElementById('system-proxy-port').value);
        const useHTTPS = document.getElementById('system-proxy-https').checked;
        const bypassList = document.getElementById('system-proxy-bypass').value.split(',').map(s => s.trim());
        
        await window.backend.App.UpdateSystemProxyConfig(host, port, useHTTPS, bypassList);
        alert('System proxy configuration updated');
    } catch (error) {
        console.error('Error updating system proxy config:', error);
        alert('Error: ' + error.message);
    }
}

// ==================== VPN Mode Functions ====================

async function startVPNMode() {
    if (!window.backend || !window.backend.App) return;
    try {
        // Get first active chain or empty string
        let chainID = '';
        if (chains.length > 0 && chains[0].enabled) {
            chainID = chains[0].id;
        }
        await window.backend.App.StartVPNMode(chainID);
        updateVPNStatus();
        updateActiveModesStatus();
        alert('VPN mode started');
    } catch (error) {
        console.error('Error starting VPN mode:', error);
        alert('Error: ' + error.message + '\nNote: VPN mode requires administrator/root privileges');
    }
}

async function stopVPNMode() {
    if (!window.backend || !window.backend.App) return;
    try {
        await window.backend.App.StopVPNMode();
        updateVPNStatus();
        updateActiveModesStatus();
        alert('VPN mode stopped');
    } catch (error) {
        console.error('Error stopping VPN mode:', error);
    }
}

async function updateVPNStatus() {
    if (!window.backend || !window.backend.App) return;
    try {
        const status = await window.backend.App.GetVPNStatus();
        const panel = document.getElementById('vpn-status-panel');
        if (panel) {
            if (status.error) {
                panel.innerHTML = '<p class="hint">' + status.error + '</p>';
            } else {
                panel.innerHTML = `
                    <div class="status-item">
                        <span class="status-label">Running:</span>
                        <span class="status-value ${status.running ? 'text-success' : 'text-danger'}">${status.running ? 'Yes' : 'No'}</span>
                    </div>
                    <div class="status-item">
                        <span class="status-label">Device:</span>
                        <span class="status-value">${status.device || 'N/A'}</span>
                    </div>
                    <div class="status-item">
                        <span class="status-label">IP:</span>
                        <span class="status-value">${status.ip || 'N/A'}</span>
                    </div>
                    <div class="status-item">
                        <span class="status-label">Upstream:</span>
                        <span class="status-value">${status.upstream || 'None'}</span>
                    </div>
                `;
            }
        }
    } catch (error) {
        console.error('Error getting VPN status:', error);
    }
}

// ==================== Proxy Mode Functions ====================

async function startProxyMode() {
    if (!window.backend || !window.backend.App) return;
    try {
        let chainID = '';
        if (chains.length > 0 && chains[0].enabled) {
            chainID = chains[0].id;
        }
        await window.backend.App.StartProxyMode(chainID);
        updateActiveModesStatus();
        alert('Proxy mode started - Chainify is now acting as a local proxy server');
    } catch (error) {
        console.error('Error starting proxy mode:', error);
        alert('Error: ' + error.message);
    }
}

async function stopProxyMode() {
    if (!window.backend || !window.backend.App) return;
    try {
        await window.backend.App.StopProxyMode();
        updateActiveModesStatus();
        alert('Proxy mode stopped');
    } catch (error) {
        console.error('Error stopping proxy mode:', error);
    }
}

// ==================== Individual Proxy Usage Functions ====================

async function renderIndividualProxyList() {
    if (!window.backend || !window.backend.App) return;
    
    const container = document.getElementById('individual-proxy-list');
    if (!container) return;
    
    try {
        const allNodes = await window.backend.App.GetNodes();
        
        if (allNodes.length === 0) {
            container.innerHTML = '<p class="hint">No proxy nodes configured</p>';
            return;
        }
        
        container.innerHTML = allNodes.map(node => `
            <div class="individual-proxy-item" style="display: flex; justify-content: space-between; align-items: center; padding: 10px; border-bottom: 1px solid #2d4a2d;">
                <div>
                    <strong>${escapeHtml(node.name)}</strong>
                    <span class="badge">${node.protocol}</span>
                    <span class="hint">${node.host}:${node.port}</span>
                </div>
                <button class="btn btn-sm btn-secondary" onclick="useNodeAsProxy('${node.id}')">
                    Use as Proxy
                </button>
            </div>
        `).join('');
    } catch (error) {
        console.error('Error rendering individual proxy list:', error);
    }
}

async function useNodeAsProxy(nodeID) {
    if (!window.backend || !window.backend.App) return;
    try {
        const addr = await window.backend.App.UseNodeAsProxy(nodeID);
        alert(`Node is now available as standalone proxy at ${addr}`);
        renderIndividualProxyList();
    } catch (error) {
        console.error('Error using node as proxy:', error);
        alert('Error: ' + error.message);
    }
}

// ==================== Active Modes Status ====================

async function updateActiveModesStatus() {
    if (!window.backend || !window.backend.App) return;
    
    const panel = document.getElementById('active-modes-status');
    if (!panel) return;
    
    try {
        const modes = await window.backend.App.GetActiveModes();
        
        panel.innerHTML = `
            <div class="status-item">
                <span class="status-label">System Proxy:</span>
                <span class="status-value ${modes.system_proxy_enabled ? 'text-success' : 'text-danger'}">
                    ${modes.system_proxy_enabled ? 'Enabled' : 'Disabled'}
                </span>
            </div>
            <div class="status-item">
                <span class="status-label">VPN Mode:</span>
                <span class="status-value ${modes.vpn_enabled ? 'text-success' : 'text-danger'}">
                    ${modes.vpn_enabled ? 'Active' : 'Inactive'}
                </span>
            </div>
            <div class="status-item">
                <span class="status-label">Proxy Mode:</span>
                <span class="status-value ${modes.proxy_mode_enabled ? 'text-success' : 'text-danger'}">
                    ${modes.proxy_mode_enabled ? 'Active' : 'Inactive'}
                </span>
            </div>
            <div class="status-item">
                <span class="status-label">Active Chains:</span>
                <span class="status-value">${modes.active_chains ? modes.active_chains.join(', ') : 'None'}</span>
            </div>
        `;
        
        // Also update VPN status panel
        updateVPNStatus();
    } catch (error) {
        console.error('Error getting active modes:', error);
    }
}

// Update setupEventListeners to include new buttons
const originalSetupEventListeners = setupEventListeners;
setupEventListeners = function() {
    // Call original if it exists and has been defined
    if (typeof originalSetupEventListeners === 'function' && this !== setupEventListeners) {
        // We need to re-run the original logic
    }
    
    // System Proxy buttons
    const enableSysProxyBtn = document.getElementById('btn-enable-system-proxy');
    if (enableSysProxyBtn) {
        enableSysProxyBtn.addEventListener('click', enableSystemProxy);
    }
    
    const disableSysProxyBtn = document.getElementById('btn-disable-system-proxy');
    if (disableSysProxyBtn) {
        disableSysProxyBtn.addEventListener('click', disableSystemProxy);
    }
    
    const updateSysProxyBtn = document.getElementById('btn-update-system-proxy');
    if (updateSysProxyBtn) {
        updateSysProxyBtn.addEventListener('click', updateSystemProxyConfig);
    }
    
    // VPN buttons
    const startVPNBtn = document.getElementById('btn-start-vpn');
    if (startVPNBtn) {
        startVPNBtn.addEventListener('click', startVPNMode);
    }
    
    const stopVPNBtn = document.getElementById('btn-stop-vpn');
    if (stopVPNBtn) {
        stopVPNBtn.addEventListener('click', stopVPNMode);
    }
    
    // Proxy Mode buttons
    const startProxyBtn = document.getElementById('btn-start-proxy-mode');
    if (startProxyBtn) {
        startProxyBtn.addEventListener('click', startProxyMode);
    }
    
    const stopProxyBtn = document.getElementById('btn-stop-proxy-mode');
    if (stopProxyBtn) {
        stopProxyBtn.addEventListener('click', stopProxyMode);
    }
    
    // Operation mode radio buttons
    document.querySelectorAll('input[name="operation-mode"]').forEach(radio => {
        radio.addEventListener('change', async (e) => {
            if (window.backend && window.backend.App) {
                await window.backend.App.SetOperationMode(e.target.value);
                updateActiveModesStatus();
            }
        });
    });
};

// Override loadInitialData to also load new data
const originalLoadInitialData = loadInitialData;
loadInitialData = async function() {
    await originalLoadInitialData();
    renderIndividualProxyList();
    updateActiveModesStatus();
    updateVPNStatus();
};

// Add CSS styles for new elements
const additionalStyles = `
.individual-proxy-list {
    max-height: 300px;
    overflow-y: auto;
}

.individual-proxy-item:hover {
    background-color: rgba(76, 175, 80, 0.1);
}

.mode-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
}

.mode-actions .btn {
    font-size: 0.85rem;
    padding: 8px 12px;
}

.text-success {
    color: #4CAF50;
}

.text-danger {
    color: #f44336;
}
`;

const styleSheet = document.createElement('style');
styleSheet.textContent = additionalStyles;
document.head.appendChild(styleSheet);
