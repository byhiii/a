<script setup lang="ts">
import { ref, onMounted, computed } from "vue"
import { useUserStore } from "@/stores/user"
import { useRouter } from "vue-router"
import { getDashboardFullApi, type DashboardFullData } from "@/api/dashboard"
import { updateBookingStatusApi } from "@/api/booking-mgmt"
import { showToast } from "@/utils/toast"

const user = useUserStore()
const router = useRouter()
const loading = ref(true)

const data = ref<DashboardFullData>({
  service_count: 0, today_bookings: 0, week_bookings: 0, pending_count: 0,
  today_schedule: [], upcoming: [], trends: []
})

const stats = computed(() => [
  { label: "服务项目", value: data.value.service_count, color: "#8b5cf6", icon: "📋" },
  { label: "今日预约", value: data.value.today_bookings, color: "#22c55e", icon: "📅" },
  { label: "待确认", value: data.value.pending_count, color: "#f59e0b", icon: "⏳" },
  { label: "本周预约", value: data.value.week_bookings, color: "#06b6d4", icon: "📊" },
])

const bookingLink = computed(() => `${window.location.origin}/#/book/${user.slug}`)

async function copyLink() {
  try {
    await navigator.clipboard.writeText(bookingLink.value)
    showToast("预约链接已复制", "success")
  } catch {
    showToast("复制失败", "error")
  }
}

async function fetchDashboard() {
  try {
    const res = await getDashboardFullApi()
    data.value = res.data
  } catch {
    console.error("获取仪表盘数据失败")
  } finally {
    loading.value = false
  }
}

async function quickAction(bookingId: number, status: string) {
  try {
    await updateBookingStatusApi(bookingId, { status })
    await fetchDashboard()
  } catch {
    console.error("操作失败")
  }
}

const statusLabel: Record<string, { text: string; cls: string }> = {
  pending:   { text: "待确认", cls: "bg-yellow-500/10 text-yellow-400" },
  confirmed: { text: "已确认", cls: "bg-green-500/10 text-green-400" },
  completed: { text: "已完成", cls: "bg-blue-500/10 text-blue-400" },
  cancelled: { text: "已取消", cls: "bg-slate-500/10 text-slate-400" },
  no_show:   { text: "未到",   cls: "bg-red-500/10 text-red-400" },
}

const maxTrend = computed(() => Math.max(1, ...data.value.trends.map(t => t.count)))

// ===== WebSocket 实时推送 =====
function connectWS() {
  const token = localStorage.getItem("token")
  if (!token) return
  const protocol = location.protocol === "https:" ? "wss" : "ws"
  const wsUrl = `${protocol}://localhost:8080/api/v1/ws?token=${token}`
  const ws = new WebSocket(wsUrl)
  ws.onopen = () => console.log("[WS] 已连接")
  ws.onmessage = (event) => {
    try {
      const msg = JSON.parse(event.data)
      if (msg.type === "new_booking") {
        showToast(`🔔 新预约: ${msg.data.customer_name} · ${msg.data.service_name}`, "success")
        fetchDashboard()
      }
    } catch {}
  }
  ws.onclose = () => { console.log("[WS] 断开，3秒后重连"); setTimeout(connectWS, 3000) }
  ws.onerror = () => ws.close()
}

onMounted(() => {
  fetchDashboard()
  connectWS()
})
</script>

<template>
  <div class="p-8 space-y-8">
    <!-- 加载 -->
    <div v-if="loading" class="text-center py-20">
      <div class="inline-block w-10 h-10 border-2 border-purple-500 border-t-transparent rounded-full animate-spin" />
    </div>

    <template v-else>
      <!-- 欢迎卡片 -->
      <div class="glass-card p-8 relative overflow-hidden">
        <div class="absolute top-0 right-0 w-64 h-64 bg-purple-500/10 rounded-full blur-3xl -translate-y-1/2 translate-x-1/4" />
        <div class="relative z-10 flex items-center justify-between flex-wrap gap-4">
          <div>
            <p class="text-slate-400 text-sm mb-1">早上好</p>
            <h2 class="text-3xl font-bold text-white mb-2">{{ user.name }}</h2>
            <div class="flex items-center gap-3 mt-3">
              <code class="px-3 py-1.5 rounded-lg bg-white/5 text-sm text-slate-400 font-mono">
                /book/{{ user.slug }}
              </code>
              <button @click="copyLink" class="px-3 py-1.5 rounded-lg bg-purple-500/10 text-purple-400 text-sm hover:bg-purple-500/20 transition-colors">
                📋 复制链接
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- 统计卡片 -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-5">
        <div v-for="s in stats" :key="s.label" class="glass-card p-5">
          <div class="flex items-center justify-between mb-3">
            <span class="text-xl">{{ s.icon }}</span>
          </div>
          <div class="text-3xl font-bold text-white mb-1">{{ s.value }}</div>
          <div class="text-sm text-slate-500">{{ s.label }}</div>
        </div>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- 今日排期 -->
        <div class="lg:col-span-2 glass-card p-6">
          <h3 class="text-white font-semibold mb-4">📋 今日排期</h3>
          <div v-if="data.today_schedule.length === 0" class="text-center py-8 text-slate-500 text-sm">
            今日暂无预约
          </div>
          <div v-else class="space-y-2">
            <div v-for="b in data.today_schedule" :key="b.id"
              class="flex items-center gap-4 p-3 rounded-xl bg-white/[0.02] hover:bg-white/[0.04] transition-colors group"
            >
              <span class="text-emerald-400 font-mono text-sm w-12">{{ b.time }}</span>
              <div class="flex-1 min-w-0">
                <div class="text-white text-sm font-medium truncate">{{ b.customer_name }}</div>
                <div class="text-slate-500 text-xs">{{ b.service_name }}</div>
              </div>
              <span class="text-xs px-2 py-1 rounded-full" :class="statusLabel[b.status]?.cls">
                {{ statusLabel[b.status]?.text }}
              </span>
            </div>
          </div>
        </div>

        <!-- 趋势图 -->
        <div class="glass-card p-6">
          <h3 class="text-white font-semibold mb-4">📈 近7天预约</h3>
          <div class="flex items-end justify-between gap-1 h-32">
            <div v-for="t in data.trends" :key="t.date" class="flex-1 flex flex-col items-center gap-1">
              <div class="w-full rounded-t-sm transition-all"
                :style="{
                  height: (t.count / maxTrend * 100) + '%',
                  minHeight: t.count > 0 ? '4px' : '1px',
                  background: t.count > 0 ? 'linear-gradient(to top, #8b5cf6, #06b6d4)' : 'rgba(255,255,255,0.05)'
                }"
              />
              <span class="text-[10px] text-slate-600">{{ t.date }}</span>
            </div>
          </div>
          <div class="flex justify-between mt-2 text-xs text-slate-600">
            <span v-for="t in data.trends" :key="t.date" class="flex-1 text-center">{{ t.count }}</span>
          </div>
        </div>
      </div>

      <!-- 待处理 -->
      <div class="glass-card p-6">
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-white font-semibold">⚡ 待处理预约</h3>
          <router-link to="/bookings" class="text-sm text-purple-400 hover:text-purple-300 transition-colors">
            查看全部 →
          </router-link>
        </div>
        <div v-if="data.upcoming.length === 0" class="text-center py-8 text-slate-500 text-sm">
          暂无待处理预约
        </div>
        <div v-else class="space-y-3">
          <div v-for="b in data.upcoming" :key="b.id"
            class="flex items-center gap-4 p-4 rounded-xl bg-white/[0.02] hover:bg-white/[0.04] transition-colors"
          >
            <div class="flex-1">
              <div class="flex items-center gap-2 mb-0.5">
                <span class="text-white font-medium">{{ b.customer_name }}</span>
                <span class="text-slate-500 text-sm">{{ b.customer_phone }}</span>
              </div>
              <div class="text-slate-500 text-xs">{{ b.service_name }} · {{ b.book_date }} {{ b.book_time }}</div>
            </div>
            <span class="text-xs px-2 py-1 rounded-full" :class="statusLabel[b.status]?.cls">
              {{ statusLabel[b.status]?.text }}
            </span>
            <div class="flex gap-2">
              <button v-if="b.status === 'pending'"
                @click="quickAction(b.id, 'confirmed')"
                class="px-3 py-1.5 text-xs rounded-lg bg-green-500/10 text-green-400 hover:bg-green-500/20 transition-colors"
              >
                确认
              </button>
              <button v-if="b.status === 'confirmed'"
                @click="quickAction(b.id, 'completed')"
                class="px-3 py-1.5 text-xs rounded-lg bg-blue-500/10 text-blue-400 hover:bg-blue-500/20 transition-colors"
              >
                完成
              </button>
              <button v-if="b.status === 'pending' || b.status === 'confirmed'"
                @click="quickAction(b.id, 'cancelled')"
                class="px-3 py-1.5 text-xs rounded-lg bg-red-500/10 text-red-400 hover:bg-red-500/20 transition-colors"
              >
                取消
              </button>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>
