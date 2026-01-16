<template>
  <div class="dashboard">
    <h2>Dashboard</h2>

    <div class="stats-grid">
      <!-- Speed Graphs -->
      <div class="stat-card">
        <h3>Speed</h3>
        <div class="graph-container">
          <SpeedGraph :data="speedData" />
        </div>
      </div>

      <!-- Latency Graph -->
      <div class="stat-card">
        <h3>Latency</h3>
        <div class="graph-container">
          <LatencyGraph :data="latencyData" />
        </div>
      </div>

      <!-- Packet Loss -->
      <div class="stat-card">
        <h3>Packet Loss</h3>
        <div class="graph-container">
          <PacketLossGraph :data="packetLossData" />
        </div>
      </div>

      <!-- Connection Info -->
      <div class="stat-card connection-info">
        <h3>Connection Info</h3>
        <div class="info-grid">
          <div class="info-item">
            <span class="label">IP Address</span>
            <span class="value">{{ connectionInfo.ip }}</span>
          </div>
          <div class="info-item">
            <span class="label">Location</span>
            <span class="value">{{ connectionInfo.location }}</span>
          </div>
          <div class="info-item">
            <span class="label">Uptime</span>
            <span class="value">{{ connectionInfo.uptime }}</span>
          </div>
          <div class="info-item">
            <span class="label">Protocol</span>
            <span class="value">{{ connectionInfo.protocol }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Quick Actions -->
    <div class="quick-actions">
      <button @click="runSpeedTest" class="action-button" :disabled="isTesting">
        <span v-if="isTesting">Testing...</span>
        <span v-else>Speed Test</span>
      </button>
      <button @click="checkForLeaks" class="action-button" :disabled="isChecking">
        <span v-if="isChecking">Checking...</span>
        <span v-else>Leak Test</span>
      </button>
      <button @click="refreshStats" class="action-button">
        Refresh
      </button>
    </div>
  </div>
</template>

<script>
import SpeedGraph from './SpeedGraph.vue'
import LatencyGraph from './LatencyGraph.vue'
import PacketLossGraph from './PacketLossGraph.vue'
import { invoke } from '@tauri-apps/api/tauri'

export default {
  name: 'Dashboard',
  components: {
    SpeedGraph,
    LatencyGraph,
    PacketLossGraph
  },
  data() {
    return {
      speedData: [],
      latencyData: [],
      packetLossData: [],
      connectionInfo: {
        ip: 'Loading...',
        location: 'Loading...',
        uptime: '0m',
        protocol: 'None'
      },
      isTesting: false,
      isChecking: false,
      statsInterval: null
    }
  },
  mounted() {
    this.loadStats()
    this.startStatsUpdates()
  },
  beforeUnmount() {
    if (this.statsInterval) {
      clearInterval(this.statsInterval)
    }
  },
  methods: {
    async loadStats() {
      try {
        const stats = await invoke('get_stats')
        this.updateStats(stats)
      } catch (error) {
        console.error('Failed to load stats:', error)
      }
    },
    updateStats(stats) {
      // Update speed data
      const now = Date.now()
      this.speedData.push({
        time: now,
        upload: this.parseSpeed(stats.upload),
        download: this.parseSpeed(stats.download)
      })

      // Keep only last 60 data points (1 minute at 1Hz)
      if (this.speedData.length > 60) {
        this.speedData.shift()
      }

      // Update latency data
      this.latencyData.push({
        time: now,
        latency: parseInt(stats.latency)
      })

      if (this.latencyData.length > 60) {
        this.latencyData.shift()
      }

      // Update packet loss (mock data for now)
      this.packetLossData.push({
        time: now,
        loss: Math.random() * 2 // 0-2% random loss
      })

      if (this.packetLossData.length > 60) {
        this.packetLossData.shift()
      }

      // Update connection info
      this.connectionInfo.uptime = stats.uptime
    },
    parseSpeed(speedStr) {
      // Parse speed strings like "1.2 MB/s" to numbers
      const match = speedStr.match(/(\d+(?:\.\d+)?)\s*(KB|MB|GB)/)
      if (!match) return 0

      const value = parseFloat(match[1])
      const unit = match[2]

      switch (unit) {
        case 'KB': return value * 1024
        case 'MB': return value * 1024 * 1024
        case 'GB': return value * 1024 * 1024 * 1024
        default: return value
      }
    },
    startStatsUpdates() {
      this.statsInterval = setInterval(() => {
        this.loadStats()
      }, 1000) // Update every second
    },
    async runSpeedTest() {
      if (this.isTesting) return

      this.isTesting = true
      try {
        // In a real implementation, this would call a speed test API
        // For now, we'll simulate a speed test
        await new Promise(resolve => setTimeout(resolve, 3000))

        // Mock speed test results
        const results = {
          download: '45.2 MB/s',
          upload: '12.8 MB/s',
          ping: 23,
          jitter: 2
        }

        this.$emit('speed-test-completed', results)
        this.showNotification('Speed test completed', 'success')
      } catch (error) {
        console.error('Speed test failed:', error)
        this.showNotification('Speed test failed', 'error')
      } finally {
        this.isTesting = false
      }
    },
    async checkForLeaks() {
      if (this.isChecking) return

      this.isChecking = true
      try {
        // In a real implementation, this would check for DNS/WebRTC/IPv6 leaks
        await new Promise(resolve => setTimeout(resolve, 2000))

        // Mock leak test results
        const results = {
          dns: false,
          webrtc: false,
          ipv6: false
        }

        this.$emit('leak-test-completed', results)

        const hasLeaks = Object.values(results).some(leak => leak)
        if (hasLeaks) {
          this.showNotification('Leaks detected! Check your settings.', 'warning')
        } else {
          this.showNotification('No leaks detected', 'success')
        }
      } catch (error) {
        console.error('Leak test failed:', error)
        this.showNotification('Leak test failed', 'error')
      } finally {
        this.isChecking = false
      }
    },
    async refreshStats() {
      await this.loadStats()
      this.showNotification('Stats refreshed', 'info')
    },
    showNotification(message, type) {
      // Emit notification event to parent
      this.$emit('notification', { message, type })
    }
  }
}
</script>

<style scoped>
.dashboard {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.dashboard h2 {
  margin-bottom: 24px;
  font-size: 24px;
  font-weight: 500;
  color: var(--text-primary);
}

.stats-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  grid-template-rows: 1fr 1fr;
  gap: 16px;
  flex: 1;
  margin-bottom: 24px;
}

.stat-card {
  background: rgba(42, 42, 42, 0.5);
  border-radius: 8px;
  padding: 16px;
  border: 1px solid var(--border-color);
}

.stat-card h3 {
  font-size: 16px;
  font-weight: 500;
  color: var(--text-primary);
  margin-bottom: 12px;
}

.graph-container {
  height: 120px;
}

.connection-info {
  grid-column: 1 / -1;
}

.info-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.info-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 0;
  border-bottom: 1px solid var(--border-color);
}

.info-item:last-child {
  border-bottom: none;
}

.label {
  font-size: 12px;
  color: var(--text-secondary);
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.value {
  font-size: 14px;
  color: var(--text-primary);
  font-weight: 500;
}

.quick-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
}

.action-button {
  padding: 12px 24px;
  background: linear-gradient(135deg, var(--accent-primary), var(--accent-secondary));
  border: none;
  border-radius: 6px;
  color: #0a0a0a;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s ease;
}

.action-button:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.3);
}

.action-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
  transform: none;
}

@media (max-width: 768px) {
  .stats-grid {
    grid-template-columns: 1fr;
    grid-template-rows: repeat(4, auto);
  }

  .connection-info {
    grid-column: 1;
  }

  .quick-actions {
    flex-direction: column;
    align-items: center;
  }

  .action-button {
    width: 100%;
    max-width: 200px;
  }
}
</style>