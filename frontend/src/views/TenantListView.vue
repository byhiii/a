<script setup lang="ts">
import { ref, onMounted } from "vue"
import { useRouter } from "vue-router"
import { getTenantsApi, type TenantPublicItem } from "@/api/tenant"
import { useCustomerStore } from "@/stores/customer"

const router = useRouter()
const customerStore = useCustomerStore()

const tenants = ref<TenantPublicItem[]>([])
const total = ref(0)
const loading = ref(true)
const page = ref(1)
const searchText = ref("")

onMounted(async () => {
  try {
    const res = await getTenantsApi(1, 50)
    tenants.value = res.data.list
    total.value = res.data.total
  } catch {
    console.error("获取租户列表失败")
  } finally {
    loading.value = false
  }
})

const filteredTenants = () => {
  if (!searchText.value) return tenants.value
  const kw = searchText.value.toLowerCase()
  return tenants.value.filter(t =>
    t.name.toLowerCase().includes(kw) ||
    t.slug.toLowerCase().includes(kw) ||
    t.first_service.toLowerCase().includes(kw)
  )
}

function goDetail(slug: string) {
  router.push(`/tenants/${slug}`)
}

function logout() {
  customerStore.logout()
  router.push("/customer/login")
}

const typeColors: Record<number, { bg: string; border: string; icon: string }> = {
  0: { bg: "rgba(139,92,246,0.12)", border: "rgba(139,92,246,0.25)", icon: "🦷" },
  1: { bg: "rgba(34,197,94,0.12)", border: "rgba(34,197,94,0.25)", icon: "🚗" },
  2: { bg: "rgba(6,182,212,0.12)", border: "rgba(6,182,212,0.25)", icon: "🎹" },
  3: { bg: "rgba(245,158,11,0.12)", border: "rgba(245,158,11,0.25)", icon: "⚖️" },
  4: { bg: "rgba(239,68,68,0.12)", border: "rgba(239,68,68,0.25)", icon: "🧠" },
  5: { bg: "rgba(168,85,247,0.12)", border: "rgba(168,85,247,0.25)", icon: "💪" },
}

function pickColor(idx: number) {
  return typeColors[idx % 6]
}
</script>

<template>
  <div class="min-h-screen relative z-10 px-6 py-8 max-w-6xl mx-auto">
    <!-- 顶部导航 -->
    <div class="flex items-center justify-between mb-10">
      <div>
        <h1 class="text-3xl font-bold text-white mb-1">🏢 发现服务</h1>
        <p class="text-slate-500 text-sm">选择服务商，在线预约</p>
      </div>
      <div class="flex items-center gap-4">
        <!-- 搜索框 -->
        <div class="relative">
          <input
            v-model="searchText"
            type="text"
            class="input-field !py-2 !text-sm w-56"
            placeholder="🔍 搜索服务商..."
          />
        </div>
        <!-- 用户信息 -->
        <div class="flex items-center gap-3">
          <template v-if="customerStore.isLoggedIn">
            <router-link to="/my-bookings" class="text-sm text-slate-400 hover:text-emerald-400 transition-colors">
              📋 我的预约
            </router-link>
            <span class="text-slate-600">|</span>
            <span class="text-sm text-slate-400">{{ customerStore.name }}</span>
            <button @click="logout" class="text-sm text-slate-500 hover:text-red-400 transition-colors">
              退出
            </button>
          </template>
          <template v-else>
            <router-link to="/customer/login" class="btn-primary !py-2 !text-sm" style="background: linear-gradient(135deg, #10b981, #06b6d4)">
              登录
            </router-link>
            <router-link to="/customer/register" class="text-sm text-slate-400 hover:text-white transition-colors">
              注册
            </router-link>
          </template>
        </div>
      </div>
    </div>

    <!-- 加载态 -->
    <div v-if="loading" class="text-center py-20">
      <div class="inline-block w-10 h-10 border-2 border-emerald-500 border-t-transparent rounded-full animate-spin" />
      <p class="text-slate-500 mt-4">加载中...</p>
    </div>

    <!-- 无数据 -->
    <div v-else-if="filteredTenants().length === 0" class="text-center py-20">
      <div class="text-5xl mb-4">🔍</div>
      <p class="text-slate-400">暂无匹配的服务商</p>
    </div>

    <!-- 卡片网格 -->
    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
      <div
        v-for="(t, idx) in filteredTenants()"
        :key="t.id"
        @click="goDetail(t.slug)"
        class="glass-card p-6 cursor-pointer group relative overflow-hidden transition-all duration-300 hover:-translate-y-1"
        :style="{ borderColor: pickColor(idx).border }"
      >
        <!-- 背景光晕 -->
        <div class="absolute top-0 right-0 w-32 h-32 rounded-full blur-3xl opacity-0 group-hover:opacity-100 transition-opacity"
          :style="{ background: pickColor(idx).border }"
        />
        <div class="relative z-10">
          <div class="flex items-start justify-between mb-4">
            <div class="w-12 h-12 rounded-xl flex items-center justify-center text-xl"
              :style="{ background: pickColor(idx).bg }"
            >
              {{ pickColor(idx).icon }}
            </div>
            <div class="flex items-center gap-1 px-2 py-1 rounded-full bg-white/5 text-xs text-slate-500">
              📅 {{ t.booking_count }} 预约
            </div>
          </div>
          <h3 class="text-lg font-bold text-white mb-1 group-hover:text-emerald-400 transition-colors">
            {{ t.name }}
          </h3>
          <p class="text-sm text-slate-500 mb-3">
            {{ t.first_service || '暂无服务' }}
            <template v-if="t.service_count > 1">
              等 {{ t.service_count }} 项服务
            </template>
          </p>
          <div class="flex items-center justify-between">
            <span class="text-xs text-slate-600">/book/{{ t.slug }}</span>
            <span class="text-emerald-400 text-sm opacity-0 group-hover:opacity-100 transition-all transform translate-x-2 group-hover:translate-x-0">
              查看详情 →
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- 底部提示 -->
    <div v-if="!loading && filteredTenants().length > 0" class="text-center mt-10">
      <p class="text-slate-600 text-xs">
        共 {{ total }} 家服务商 · 选择后即可在线预约
      </p>
    </div>
  </div>
</template>
