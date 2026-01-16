<template>
  <div id="app" :class="theme">
    <div class="app-container">
      <!-- Header -->
      <header class="app-header">
        <div class="logo">
          <h1>V2raySignted</h1>
        </div>
        <div class="header-actions">
          <button @click="toggleTheme" class="theme-toggle">
            <span v-if="theme === 'dark'">☀️</span>
            <span v-else>🌙</span>
          </button>
          <button @click="showSettings = true" class="settings-button">
            ⚙️
          </button>
        </div>
      </header>

      <!-- Main Content -->
      <main class="main-content">
        <div class="content-grid">
          <!-- Connection Manager -->
          <div class="grid-item connection-section">
            <ConnectionManager
              @open-server-selector="showServerSelector = true"
              @open-profile-manager="showProfileManager = true"
            />
          </div>

          <!-- Dashboard -->
          <div class="grid-item dashboard-section">
            <Dashboard />
          </div>

          <!-- Server Map -->
          <div class="grid-item map-section">
            <WorldMap />
          </div>
        </div>
      </main>

      <!-- Modals -->
      <ServerSelector
        v-if="showServerSelector"
        @close="showServerSelector = false"
        @select-server="onServerSelected"
      />

      <ProfileManager
        v-if="showProfileManager"
        @close="showProfileManager = false"
      />

      <SettingsPanel
        v-if="showSettings"
        @close="showSettings = false"
      />

      <!-- Notifications -->
      <NotificationSystem />
    </div>
  </div>
</template>

<script>
import ConnectionManager from './components/ConnectionManager.vue'
import Dashboard from './components/Dashboard.vue'
import WorldMap from './components/WorldMap.vue'
import ServerSelector from './components/ServerSelector.vue'
import ProfileManager from './components/ProfileManager.vue'
import SettingsPanel from './components/SettingsPanel.vue'
import NotificationSystem from './components/NotificationSystem.vue'

export default {
  name: 'App',
  components: {
    ConnectionManager,
    Dashboard,
    WorldMap,
    ServerSelector,
    ProfileManager,
    SettingsPanel,
    NotificationSystem
  },
  data() {
    return {
      theme: 'dark',
      showServerSelector: false,
      showProfileManager: false,
      showSettings: false
    }
  },
  mounted() {
    // Load theme from settings
    this.loadTheme()
    // Initialize WebSocket connection for real-time updates
    this.initWebSocket()
  },
  methods: {
    toggleTheme() {
      this.theme = this.theme === 'dark' ? 'light' : 'dark'
      this.saveTheme()
      this.applyTheme()
    },
    loadTheme() {
      const savedTheme = localStorage.getItem('v2raysignted-theme')
      if (savedTheme) {
        this.theme = savedTheme
      }
      this.applyTheme()
    },
    saveTheme() {
      localStorage.setItem('v2raysignted-theme', this.theme)
    },
    applyTheme() {
      document.documentElement.setAttribute('data-theme', this.theme)
    },
    initWebSocket() {
      // WebSocket connection for real-time updates from core
      try {
        const ws = new WebSocket('ws://127.0.0.1:3001/ws')

        ws.onmessage = (event) => {
          const data = JSON.parse(event.data)
          this.handleWebSocketMessage(data)
        }

        ws.onclose = () => {
          console.log('WebSocket connection closed')
          // Attempt to reconnect after a delay
          setTimeout(() => this.initWebSocket(), 5000)
        }

        ws.onerror = (error) => {
          console.error('WebSocket error:', error)
        }
      } catch (error) {
        console.error('Failed to initialize WebSocket:', error)
      }
    },
    handleWebSocketMessage(data) {
      if (data.type === 'status_update') {
        // Update connection status across components
        this.$emit('status-update', data)
      }
    },
    onServerSelected(server) {
      // Handle server selection
      this.showServerSelector = false
      // Emit event to update connection manager
      this.$emit('server-selected', server)
    }
  }
}
</script>

<style>
/* Global Styles */
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

html, body {
  height: 100%;
  font-family: 'Roboto Mono', monospace;
  overflow: hidden;
}

#app {
  height: 100vh;
  background: var(--bg-primary);
  color: var(--text-primary);
  transition: background-color 0.3s ease, color 0.3s ease;
}

.app-container {
  height: 100%;
  display: flex;
  flex-direction: column;
}

/* Header */
.app-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 24px;
  background: rgba(26, 26, 26, 0.8);
  backdrop-filter: blur(10px);
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.logo h1 {
  font-size: 24px;
  font-weight: 700;
  background: linear-gradient(135deg, #00d4ff, #39ff14);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.theme-toggle, .settings-button {
  background: rgba(255, 255, 255, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  border-radius: 8px;
  padding: 8px 12px;
  color: var(--text-primary);
  cursor: pointer;
  transition: all 0.3s ease;
  font-size: 16px;
}

.theme-toggle:hover, .settings-button:hover {
  background: rgba(255, 255, 255, 0.2);
  border-color: rgba(255, 255, 255, 0.3);
}

/* Main Content */
.main-content {
  flex: 1;
  padding: 24px;
  overflow-y: auto;
}

.content-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  grid-template-rows: auto auto;
  gap: 24px;
  height: 100%;
}

.grid-item {
  background: rgba(26, 26, 26, 0.8);
  backdrop-filter: blur(10px);
  border-radius: 12px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  padding: 24px;
}

.connection-section {
  grid-column: 1;
  grid-row: 1;
}

.dashboard-section {
  grid-column: 2;
  grid-row: 1;
}

.map-section {
  grid-column: 1 / -1;
  grid-row: 2;
  min-height: 400px;
}

/* Theme Variables */
:root {
  --bg-primary: #0a0a0a;
  --bg-secondary: #1a1a1a;
  --bg-tertiary: #2a2a2a;
  --text-primary: #ffffff;
  --text-secondary: #b0b0b0;
  --accent-primary: #00d4ff;
  --accent-secondary: #39ff14;
  --border-color: rgba(255, 255, 255, 0.1);
}

[data-theme="light"] {
  --bg-primary: #f5f5f5;
  --bg-secondary: #ffffff;
  --bg-tertiary: #e0e0e0;
  --text-primary: #0a0a0a;
  --text-secondary: #666666;
  --accent-primary: #0066cc;
  --accent-secondary: #009900;
  --border-color: rgba(0, 0, 0, 0.1);
}

/* Responsive Design */
@media (max-width: 1200px) {
  .content-grid {
    grid-template-columns: 1fr;
    grid-template-rows: auto auto auto;
  }

  .connection-section {
    grid-column: 1;
    grid-row: 1;
  }

  .dashboard-section {
    grid-column: 1;
    grid-row: 2;
  }

  .map-section {
    grid-column: 1;
    grid-row: 3;
  }
}

@media (max-width: 768px) {
  .main-content {
    padding: 16px;
  }

  .app-header {
    padding: 12px 16px;
  }

  .grid-item {
    padding: 16px;
  }
}
</style>