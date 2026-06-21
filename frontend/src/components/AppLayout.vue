<script setup lang="ts">
import { useRouter, useRoute } from "vue-router"
import { useUserStore } from "@/stores/user"
import { computed } from "vue"

const router = useRouter()
const route = useRoute()
const user = useUserStore()

const menuItems = [
  { path: "/dashboard", name: "Dashboard", label: "仪表盘", icon: "📊" },
  { path: "/bookings", name: "Bookings", label: "预约管理", icon: "📅" },
  { path: "/customers", name: "Customers", label: "客户管理", icon: "👥" },
  { path: "/services", name: "Services", label: "服务管理", icon: "◆" },
  { path: "/schedule", name: "Schedule", label: "工作时间", icon: "🕐" },
  { path: "/settings", name: "Settings", label: "店铺设置", icon: "⚙️" },
]

const currentTitle = computed(() => {
  const item = menuItems.find(m => route.path === m.path)
  return item?.label || "仪表盘"
})

function logout() {
  user.logout()
  router.replace("/login")
}
</script>

<template>
  <div class="flex h-screen relative z-10">
    <!-- 侧边栏 -->
    <aside class="w-60 shrink-0 border-r border-white/5 flex flex-col bg-white/[0.02] backdrop-blur-xl">
      <div class="h-20 flex items-center gap-3 px-6 border-b border-white/5">
        <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-purple-500 to-cyan-400 flex items-center justify-center text-white text-sm font-bold shadow-lg shadow-purple-500/25">
          S
        </div>
        <span class="font-semibold text-white text-base tracking-tight">调度平台</span>
      </div>

      <nav class="flex-1 py-4 px-3 space-y-1">
        <router-link
          v-for="item in menuItems" :key="item.name" :to="item.path"
          class="flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm transition-all duration-200"
          :class="route.path === item.path
            ? 'bg-white/10 text-white font-semibold shadow-sm'
            : 'text-slate-400 hover:text-white hover:bg-white/5'"
        >
          <span class="text-base w-6 text-center">{{ item.icon }}</span>
          {{ item.label }}
        </router-link>
      </nav>

      <div class="p-4 border-t border-white/5">
        <div class="flex items-center gap-3 p-3 rounded-xl bg-white/[0.03]">
          <div class="w-8 h-8 rounded-full bg-gradient-to-br from-purple-500 to-cyan-400 flex items-center justify-center text-xs font-bold text-white">
            {{ user.name?.charAt(0) || "U" }}
          </div>
          <div class="flex-1 min-w-0">
            <div class="text-sm text-white font-medium truncate">{{ user.name }}</div>
            <div class="text-xs text-slate-500 truncate">{{ user.email }}</div>
          </div>
        </div>
        <button
          @click="logout"
          class="w-full mt-2 py-2 text-xs text-slate-500 hover:text-red-400 rounded-lg hover:bg-white/5 transition-colors"
        >
          退出登录
        </button>
      </div>
    </aside>

    <!-- 主内容 -->
    <main class="flex-1 overflow-auto">
      <div class="h-20 flex items-center px-8 border-b border-white/5">
        <h1 class="text-xl font-bold text-white">{{ currentTitle }}</h1>
      </div>
      <div class="page-enter-active">
        <RouterView />
      </div>
    </main>
  </div>
</template>
