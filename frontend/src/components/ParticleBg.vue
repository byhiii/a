<script setup lang="ts">
import { onMounted, onUnmounted } from "vue"

let animId = 0
let ctx: CanvasRenderingContext2D | null = null

interface Particle {
  x: number; y: number; vx: number; vy: number; r: number; alpha: number
}

let particles: Particle[] = []

function init() {
  const canvas = document.getElementById("particles-canvas") as HTMLCanvasElement
  if (!canvas) return
  ctx = canvas.getContext("2d")!
  resize()
  particles = Array.from({ length: 80 }, () => ({
    x: Math.random() * canvas.width,
    y: Math.random() * canvas.height,
    vx: (Math.random() - 0.5) * 0.4,
    vy: (Math.random() - 0.5) * 0.4,
    r: Math.random() * 2 + 0.5,
    alpha: Math.random() * 0.4 + 0.1
  }))
  animate()
}

function resize() {
  const canvas = document.getElementById("particles-canvas") as HTMLCanvasElement
  canvas.width = window.innerWidth
  canvas.height = window.innerHeight
}

function animate() {
  if (!ctx) return
  const canvas = ctx.canvas
  ctx.clearRect(0, 0, canvas.width, canvas.height)

  for (const p of particles) {
    p.x += p.vx
    p.y += p.vy
    if (p.x < 0) p.x = canvas.width
    if (p.x > canvas.width) p.x = 0
    if (p.y < 0) p.y = canvas.height
    if (p.y > canvas.height) p.y = 0

    ctx.beginPath()
    ctx.arc(p.x, p.y, p.r, 0, Math.PI * 2)
    ctx.fillStyle = `rgba(139, 92, 246, ${p.alpha})`
    ctx.fill()

    // 连线
    for (const q of particles) {
      const dx = p.x - q.x
      const dy = p.y - q.y
      const dist = Math.sqrt(dx * dx + dy * dy)
      if (dist < 120) {
        ctx.beginPath()
        ctx.moveTo(p.x, p.y)
        ctx.lineTo(q.x, q.y)
        ctx.strokeStyle = `rgba(6, 182, 212, ${0.04 * (1 - dist / 120)})`
        ctx.lineWidth = 0.5
        ctx.stroke()
      }
    }
  }
  animId = requestAnimationFrame(animate)
}

onMounted(init)
onUnmounted(() => cancelAnimationFrame(animId))
window.addEventListener("resize", resize)
</script>

<template>
  <canvas id="particles-canvas" />
</template>
