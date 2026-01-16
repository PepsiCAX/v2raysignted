<template>
  <div class="connection-manager">
    <div class="header">
      <h2>Connection Manager</h2>
      <div class="status-indicator" :class="connectionStatus">
        <span class="status-dot"></span>
        {{ statusText }}
      </div>
    </div>

    <div class="quick-connect">
      <button
        class="connect-button"
        :class="{ connected: isConnected, connecting: isConnecting }"
        @click="toggleConnection"
        :disabled="isConnecting"
      >
        <span v-if="isConnecting">Connecting...</span>
        <span v-else-if="isConnected">Disconnect</span>
        <span v-else>Connect</span>
      </button>
    </div>

    <div class="server-info" v-if="currentServer">
      <div class="server-details">
        <h3>{{ currentServer.name }}</h3>
        <p>{{ currentServer.location }} • {{ currentServer.protocol }}</p>
        <div class="server-stats">
          <span>Ping: {{ currentServer.ping }}ms</span>
          <span>Load: {{ currentServer.load }}%</span>
        </div>
      </div>
    </div>

    <div class="controls">
      <button class="secondary-button" @click="openServerSelector">
        Change Server
      </button>
      <button class="secondary-button" @click="openProfileManager">
        Profiles
      </button>
    </div>

    <div class="advanced-toggle">
      <label class="toggle">
        <input type="checkbox" v-model="advancedMode" />
        <span class="toggle-slider"></span>
        Advanced Mode
      </label>
    </div>

    <div v-if="advancedMode" class="advanced-controls">
      <div class="control-group">
        <label>Kill Switch</label>
        <label class="toggle">
          <input type="checkbox" v-model="killSwitchEnabled" />
          <span class="toggle-slider"></span>
        </label>
      </div>
      <div class="control-group">
        <label>Auto Reconnect</label>
        <label class="toggle">
          <input type="checkbox" v-model="autoReconnectEnabled" />
          <span class="toggle-slider"></span>
        </label>
      </div>
      <div class="control-group">
        <label>Split Tunneling</label>
        <label class="toggle">
          <input type="checkbox" v-model="splitTunnelingEnabled" />
          <span class="toggle-slider"></span>
        </label>
      </div>
    </div>
  </div>
</template>

<script>
import { invoke } from '@tauri-apps/api/tauri'

export default {
  name: 'ConnectionManager',
  data() {
    return {
      isConnected: false,
      isConnecting: false,
      connectionStatus: 'disconnected',
      statusText: 'Disconnected',
      currentServer: null,
      advancedMode: false,
      killSwitchEnabled: true,
      autoReconnectEnabled: true,
      splitTunnelingEnabled: false
    }
  },
  mounted() {
    this.loadConnectionStatus()
    this.loadCurrentServer()
  },
  methods: {
    async toggleConnection() {
      if (this.isConnecting) return

      this.isConnecting = true
      try {
        if (this.isConnected) {
          await invoke('disconnect_vpn')
          this.isConnected = false
          this.connectionStatus = 'disconnected'
          this.statusText = 'Disconnected'
        } else {
          await invoke('connect_vpn', { serverId: this.currentServer?.id })
          this.isConnected = true
          this.connectionStatus = 'connected'
          this.statusText = 'Connected'
        }
      } catch (error) {
        console.error('Connection toggle failed:', error)
        this.statusText = 'Connection Failed'
        this.connectionStatus = 'error'
      } finally {
        this.isConnecting = false
      }
    },
    async loadConnectionStatus() {
      try {
        const status = await invoke('get_connection_status')
        this.isConnected = status.isConnected
        this.connectionStatus = status.isConnected ? 'connected' : 'disconnected'
        this.statusText = status.isConnected ? 'Connected' : 'Disconnected'
      } catch (error) {
        console.error('Failed to load connection status:', error)
      }
    },
    async loadCurrentServer() {
      try {
        const server = await invoke('get_current_server')
        this.currentServer = server
      } catch (error) {
        console.error('Failed to load current server:', error)
      }
    },
    openServerSelector() {
      this.$emit('open-server-selector')
    },
    openProfileManager() {
      this.$emit('open-profile-manager')
    }
  }
}
</script>

<style scoped>
.connection-manager {
  padding: 24px;
  background: rgba(26, 26, 26, 0.8);
  border-radius: 12px;
  backdrop-filter: blur(10px);
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.header h2 {
  margin: 0;
  font-size: 24px;
  font-weight: 500;
  color: #ffffff;
}

.status-indicator {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 500;
}

.status-indicator.disconnected {
  color: #b0b0b0;
}

.status-indicator.connected {
  color: #39ff14;
}

.status-indicator.connecting {
  color: #00d4ff;
}

.status-indicator.error {
  color: #ff006e;
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background-color: currentColor;
}

.quick-connect {
  margin-bottom: 24px;
}

.connect-button {
  width: 100%;
  padding: 16px;
  background: linear-gradient(135deg, #00d4ff, #39ff14);
  border: none;
  border-radius: 8px;
  color: #0a0a0a;
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s ease;
}

.connect-button:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(0, 212, 255, 0.3);
}

.connect-button.connected {
  background: linear-gradient(135deg, #ff006e, #ff4500);
}

.connect-button.connecting {
  background: linear-gradient(135deg, #ffa500, #ff8c00);
  cursor: not-allowed;
}

.server-info {
  margin-bottom: 24px;
  padding: 16px;
  background: rgba(42, 42, 42, 0.5);
  border-radius: 8px;
}

.server-details h3 {
  margin: 0 0 8px 0;
  font-size: 18px;
  color: #ffffff;
}

.server-details p {
  margin: 0 0 8px 0;
  color: #b0b0b0;
  font-size: 14px;
}

.server-stats {
  display: flex;
  gap: 16px;
  font-size: 12px;
  color: #b0b0b0;
}

.controls {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
}

.secondary-button {
  flex: 1;
  padding: 12px;
  background: rgba(255, 255, 255, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  border-radius: 6px;
  color: #ffffff;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.secondary-button:hover {
  background: rgba(255, 255, 255, 0.2);
  border-color: rgba(255, 255, 255, 0.3);
}

.advanced-toggle {
  margin-bottom: 16px;
}

.toggle {
  display: flex;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  font-size: 14px;
  color: #ffffff;
}

.toggle input {
  display: none;
}

.toggle-slider {
  position: relative;
  width: 44px;
  height: 24px;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 12px;
  transition: background 0.3s ease;
}

.toggle-slider::before {
  content: '';
  position: absolute;
  top: 2px;
  left: 2px;
  width: 20px;
  height: 20px;
  background: #ffffff;
  border-radius: 50%;
  transition: transform 0.3s ease;
}

.toggle input:checked + .toggle-slider {
  background: #00d4ff;
}

.toggle input:checked + .toggle-slider::before {
  transform: translateX(20px);
}

.advanced-controls {
  padding-top: 16px;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.control-group {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.control-group label {
  font-size: 14px;
  color: #ffffff;
}

@media (max-width: 768px) {
  .connection-manager {
    padding: 16px;
  }

  .header {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }

  .controls {
    flex-direction: column;
  }
}
</style>