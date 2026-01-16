<template>
  <div class="packet-loss-graph">
    <canvas ref="canvas" :width="width" :height="height"></canvas>
  </div>
</template>

<script>
export default {
  name: 'PacketLossGraph',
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

      const maxLoss = 5 // Max 5% for display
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

      // Draw packet loss line
      ctx.strokeStyle = '#ffa500'
      ctx.lineWidth = 2
      ctx.beginPath()

      this.data.forEach((point, index) => {
        const x = ((point.time - firstTime) / timeRange) * width
        const y = height - 10 - ((point.loss || 0) / maxLoss) * (height - 20)

        if (index === 0) {
          ctx.moveTo(x, y)
        } else {
          ctx.lineTo(x, y)
        }
      })

      ctx.stroke()

      // Current packet loss
      if (this.data.length > 0) {
        const latest = this.data[this.data.length - 1]
        ctx.fillStyle = '#ffa500'
        ctx.font = '12px Roboto Mono'
        ctx.fillText(`${latest.loss.toFixed(1)}%`, width - 35, 20)
      }
    }
  }
}
</script>

<style scoped>
.packet-loss-graph {
  width: 100%;
  height: 100%;
}

canvas {
  width: 100%;
  height: 100%;
  border-radius: 4px;
}
</style>