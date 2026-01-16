<template>
  <div class="latency-graph">
    <canvas ref="canvas" :width="width" :height="height"></canvas>
  </div>
</template>

<script>
export default {
  name: 'LatencyGraph',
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
  methods: {
    drawGraph() {
      const canvas = this.$refs.canvas
      if (!canvas) return

      const ctx = canvas.getContext('2d')
      const { width, height } = canvas

      ctx.clearRect(0, 0, width, height)

      if (this.data.length === 0) {
        ctx.fillStyle = 'rgba(255, 255, 255, 0.3)'
        ctx.font = '14px Roboto Mono'
        ctx.textAlign = 'center'
        ctx.fillText('No data', width / 2, height / 2)
        ctx.textAlign = 'left'
        return
      }

      const maxLatency = Math.max(...this.data.map(d => d.latency || 0)) * 1.2
      const firstTime = this.data[0].time
      const timeRange = this.data[this.data.length - 1].time - firstTime

      // Draw grid
      ctx.strokeStyle = 'rgba(255, 255, 255, 0.1)'
      ctx.lineWidth = 1
      for (let i = 0; i <= 4; i++) {
        const y = (height - 20) * (i / 4) + 10
        ctx.beginPath()
        ctx.moveTo(0, y)
        ctx.lineTo(width, y)
        ctx.stroke()
      }

      // Draw latency line
      ctx.strokeStyle = '#ff006e'
      ctx.lineWidth = 2
      ctx.beginPath()

      this.data.forEach((point, index) => {
        const x = ((point.time - firstTime) / timeRange) * width
        const y = height - 10 - ((point.latency || 0) / maxLatency) * (height - 20)

        if (index === 0) {
          ctx.moveTo(x, y)
        } else {
          ctx.lineTo(x, y)
        }
      })

      ctx.stroke()

      // Current latency
      if (this.data.length > 0) {
        const latest = this.data[this.data.length - 1]
        ctx.fillStyle = '#ff006e'
        ctx.font = '12px Roboto Mono'
        ctx.fillText(`${latest.latency}ms`, width - 40, 20)
      }
    }
  }
}
</script>

<style scoped>
.latency-graph {
  width: 100%;
  height: 100%;
}

canvas {
  width: 100%;
  height: 100%;
  border-radius: 4px;
}
</style>