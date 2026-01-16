<template>
  <div class="speed-graph">
    <canvas ref="canvas" :width="width" :height="height"></canvas>
    <div class="legend">
      <div class="legend-item">
        <div class="color-box download"></div>
        <span>Download</span>
      </div>
      <div class="legend-item">
        <div class="color-box upload"></div>
        <span>Upload</span>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'SpeedGraph',
  props: {
    data: {
      type: Array,
      default: () => []
    },
    width: {
      type: Number,
      default: 300
    },
    height: {
      type: Number,
      default: 120
    }
  },
  data() {
    return {
      animationFrame: null
    }
  },
  mounted() {
    this.drawGraph()
  },
  watch: {
    data: {
      handler() {
        this.drawGraph()
      },
      deep: true
    }
  },
  beforeUnmount() {
    if (this.animationFrame) {
      cancelAnimationFrame(this.animationFrame)
    }
  },
  methods: {
    drawGraph() {
      const canvas = this.$refs.canvas
      if (!canvas) return

      const ctx = canvas.getContext('2d')
      const { width, height } = canvas

      // Clear canvas
      ctx.clearRect(0, 0, width, height)

      if (this.data.length === 0) {
        this.drawEmptyState(ctx, width, height)
        return
      }

      // Calculate scales
      const maxSpeed = this.getMaxSpeed()
      const timeRange = this.getTimeRange()

      // Draw grid
      this.drawGrid(ctx, width, height, maxSpeed)

      // Draw data lines
      this.drawDataLines(ctx, width, height, maxSpeed, timeRange)
    },
    getMaxSpeed() {
      if (this.data.length === 0) return 1000000 // 1 MB/s default

      let max = 0
      this.data.forEach(point => {
        max = Math.max(max, point.upload || 0, point.download || 0)
      })

      // Add some padding
      return max * 1.2
    },
    getTimeRange() {
      if (this.data.length === 0) return 60000 // 1 minute default

      const first = this.data[0].time
      const last = this.data[this.data.length - 1].time
      return last - first
    },
    drawGrid(ctx, width, height, maxSpeed) {
      ctx.strokeStyle = 'rgba(255, 255, 255, 0.1)'
      ctx.lineWidth = 1

      // Horizontal lines
      const numLines = 4
      for (let i = 0; i <= numLines; i++) {
        const y = (height - 20) * (i / numLines) + 10
        ctx.beginPath()
        ctx.moveTo(0, y)
        ctx.lineTo(width, y)
        ctx.stroke()

        // Speed labels
        const speed = (maxSpeed * (numLines - i) / numLines) / (1024 * 1024) // Convert to MB/s
        ctx.fillStyle = 'rgba(255, 255, 255, 0.6)'
        ctx.font = '10px Roboto Mono'
        ctx.fillText(`${speed.toFixed(1)}M`, 5, y - 2)
      }

      // Vertical lines (time markers)
      const numTimeLines = 6
      for (let i = 0; i <= numTimeLines; i++) {
        const x = width * (i / numTimeLines)
        ctx.beginPath()
        ctx.moveTo(x, 10)
        ctx.lineTo(x, height - 10)
        ctx.stroke()
      }
    },
    drawDataLines(ctx, width, height, maxSpeed, timeRange) {
      const firstTime = this.data[0].time

      // Draw download line
      ctx.strokeStyle = '#39ff14'
      ctx.lineWidth = 2
      ctx.beginPath()

      this.data.forEach((point, index) => {
        const x = ((point.time - firstTime) / timeRange) * width
        const y = height - 10 - ((point.download || 0) / maxSpeed) * (height - 20)

        if (index === 0) {
          ctx.moveTo(x, y)
        } else {
          ctx.lineTo(x, y)
        }
      })

      ctx.stroke()

      // Draw upload line
      ctx.strokeStyle = '#00d4ff'
      ctx.beginPath()

      this.data.forEach((point, index) => {
        const x = ((point.time - firstTime) / timeRange) * width
        const y = height - 10 - ((point.upload || 0) / maxSpeed) * (height - 20)

        if (index === 0) {
          ctx.moveTo(x, y)
        } else {
          ctx.lineTo(x, y)
        }
      })

      ctx.stroke()

      // Draw current values
      if (this.data.length > 0) {
        const latest = this.data[this.data.length - 1]
        const downloadMB = ((latest.download || 0) / (1024 * 1024)).toFixed(1)
        const uploadMB = ((latest.upload || 0) / (1024 * 1024)).toFixed(1)

        ctx.fillStyle = '#39ff14'
        ctx.font = '12px Roboto Mono'
        ctx.fillText(`${downloadMB}M`, width - 50, 20)

        ctx.fillStyle = '#00d4ff'
        ctx.font = '12px Roboto Mono'
        ctx.fillText(`${uploadMB}M`, width - 50, 35)
      }
    },
    drawEmptyState(ctx, width, height) {
      ctx.fillStyle = 'rgba(255, 255, 255, 0.3)'
      ctx.font = '14px Roboto Mono'
      ctx.textAlign = 'center'
      ctx.fillText('No data available', width / 2, height / 2)
      ctx.textAlign = 'left'
    }
  }
}
</script>

<style scoped>
.speed-graph {
  position: relative;
  width: 100%;
  height: 100%;
}

canvas {
  width: 100%;
  height: 100%;
  border-radius: 4px;
}

.legend {
  position: absolute;
  top: 8px;
  right: 8px;
  display: flex;
  gap: 12px;
}

.legend-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 10px;
  color: var(--text-secondary);
}

.color-box {
  width: 8px;
  height: 8px;
  border-radius: 2px;
}

.color-box.download {
  background-color: #39ff14;
}

.color-box.upload {
  background-color: #00d4ff;
}
</style>