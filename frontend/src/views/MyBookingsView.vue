<script setup lang="ts">
import { ref, onMounted } from "vue"
import { useRouter } from "vue-router"
import { getMyBookingsApi, type CustomerBookingItem } from "@/api/customer"
import { useCustomerStore } from "@/stores/customer"

const router = useRouter()
const customerStore = useCustomerStore()

const bookings = ref<CustomerBookingItem[]>([])
const loading = ref(true)

onMounted(async () => {
  // token 已在 store 初始化时从 localStorage 恢复
  if (!customerStore.isLoggedIn) {
    router.push("/customer/login")
    return
  }
  try {
    const res = await getMyBookingsApi()
    bookings.value = res.data.list
  } catch {
    console.error("获取预约列表失败")
  } finally {
    loading.value = false
  }
})

const statusLabels: Record<string, { text: string; color: string }> = {
  pending:   { text: "待确认", color: "#f59e0b" },
  confirmed: { text: "已确认", color: "#22c55e" },
  completed: { text: "已完成", color: "#06b6d4" },
  cancelled: { text: "已取消", color: "#6b7280" },
  no_show:   { text: "未到",     color: "#ef4444" },
}
</script>

<template>
  <div class="min-h-screen relative z-10 px-6 py-8 max-w-3xl mx-auto">
    <!-- 顶栏 -->
    <div class="flex items-center justify-between mb-8">
      <div>
        <h1 class="text-2xl font-bold text-white mb-1">📋 我的预约</h1>
        <p class="text-slate-500 text-sm">{{ customerStore.name }} · {{ customerStore.email }}</p>
      </div>
      <div class="flex items-center gap-3">
        <router-link to="/tenants" class="text-sm text-emerald-400 hover:text-emerald-300 transition-colors">
          ← 返回浏览
        </router-link>
        <button
          @click="() => { customerStore.logout(); router.push('/customer/login') }"
          class="text-sm text-slate-500 hover:text-red-400 transition-colors"
        >
          退出登录
        </button>
      </div>
    </div>

    <!-- 加载 -->
    <div v-if="loading" class="text-center py-20">
      <div class="inline-block w-10 h-10 border-2 border-emerald-500 border-t-transparent rounded-full animate-spin" />
    </div>

    <!-- 空 -->
    <div v-else-if="bookings.length === 0" class="glass-card p-12 text-center">
      <div class="text-5xl mb-4">📭</div>
      <p class="text-slate-400 mb-4">还没有预约记录</p>
      <router-link to="/tenants" class="btn-primary inline-block" style="background: linear-gradient(135deg, #10b981, #06b6d4)">
        去预约
      </router-link>
    </div>

    <!-- 列表 -->
    <div v-else class="space-y-4">
      <div
        v-for="b in bookings"
        :key="b.id"
        class="glass-card p-5 flex items-center justify-between group hover:border-white/10 transition-all"
      >
        <div class="flex-1">
          <div class="flex items-center gap-3 mb-1">
            <h3 class="text-white font-semibold">{{ b.service_name }}</h3>
            <span
              class="px-2 py-0.5 rounded-full text-xs font-medium"
              :style="{ background: statusLabels[b.status]?.color + '20', color: statusLabels[b.status]?.color }"
            >
              {{ statusLabels[b.status]?.text || b.status }}
            </span>
          </div>
          <p class="text-slate-400 text-sm">{{ b.tenant_name }}</p>
        </div>
        <div class="text-right">
          <div class="text-white font-mono text-sm">{{ b.book_date }}</div>
          <div class="text-emerald-400 font-mono text-sm font-semibold">{{ b.book_time }}</div>
        </div>
      </div>
    </div>
  </div>
</template>
