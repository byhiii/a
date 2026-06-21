<script setup lang="ts">
import { ref, reactive, onMounted } from "vue"
import { getCustomersApi, getCustomerBookingsApi, type CustomerListItem } from "@/api/customer-mgmt"
import type { CustomerBookingItem } from "@/api/customer"
import { showToast } from "@/utils/toast"

const list = ref<CustomerListItem[]>([])
const total = ref(0)
const loading = ref(false)
const search = ref("")
const page = ref(1)
const size = 15

// 展开查看历史
const expandedPhone = ref("")
const bookingList = ref<CustomerBookingItem[]>([])
const bookingsLoading = ref(false)

const statusLabel: Record<string, { text: string; cls: string }> = {
  pending:   { text: "待确认", cls: "bg-yellow-500/10 text-yellow-400" },
  confirmed: { text: "已确认", cls: "bg-green-500/10 text-green-400" },
  completed: { text: "已完成", cls: "bg-blue-500/10 text-blue-400" },
  cancelled: { text: "已取消", cls: "bg-slate-500/10 text-slate-400" },
  no_show:   { text: "未到",   cls: "bg-red-500/10 text-red-400" },
}

const totalPages = () => Math.ceil(total.value / size)

async function fetchList() {
  loading.value = true
  try {
    const res = await getCustomersApi({ page: page.value, size, search: search.value })
    list.value = res.data.list
    total.value = res.data.total
  } catch {
    console.error("获取客户列表失败")
  } finally {
    loading.value = false
  }
}

async function toggleHistory(phone: string) {
  if (expandedPhone.value === phone) {
    expandedPhone.value = ""
    bookingList.value = []
    return
  }
  expandedPhone.value = phone
  bookingsLoading.value = true
  try {
    const res = await getCustomerBookingsApi(phone)
    bookingList.value = res.data.list
  } catch {
    console.error("获取预约历史失败")
  } finally {
    bookingsLoading.value = false
  }
}

function doSearch() {
  page.value = 1
  fetchList()
}

function goPage(p: number) {
  if (p < 1 || p > totalPages()) return
  page.value = p
  fetchList()
}

onMounted(fetchList)
</script>

<template>
  <div class="p-8">
    <!-- 顶栏 -->
    <div class="flex items-center gap-4 mb-6">
      <div class="flex-1 flex items-center gap-3">
        <input v-model="search" @keyup.enter="doSearch" placeholder="🔍 搜索客户姓名/手机号" class="input-field !py-2 !w-56 !text-sm" />
        <button @click="doSearch" class="btn-primary !py-2 !px-5 !text-sm">搜索</button>
      </div>
      <span class="text-slate-600 text-xs">{{ total }} 位客户</span>
    </div>

    <!-- 加载 -->
    <div v-if="loading" class="text-center py-12">
      <div class="inline-block w-8 h-8 border-2 border-purple-500 border-t-transparent rounded-full animate-spin" />
    </div>

    <!-- 空 -->
    <div v-else-if="list.length === 0" class="glass-card p-16 text-center text-slate-500">
      暂无客户数据，有预约后会自动出现
    </div>

    <!-- 客户列表 -->
    <div v-else class="space-y-3">
      <div v-for="c in list" :key="c.customer_phone">
        <!-- 客户行 -->
        <div
          @click="toggleHistory(c.customer_phone)"
          class="glass-card p-5 flex items-center gap-4 cursor-pointer group hover:border-purple-500/20 transition-all"
          :class="{ 'border-purple-500/30': expandedPhone === c.customer_phone }"
        >
          <div class="w-10 h-10 rounded-full bg-purple-500/10 flex items-center justify-center text-purple-400 font-bold text-sm">
            {{ c.customer_name?.charAt(0) || '?' }}
          </div>
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2">
              <span class="text-white font-medium">{{ c.customer_name }}</span>
              <span class="text-slate-500 text-sm">{{ c.customer_phone }}</span>
            </div>
            <div class="text-slate-600 text-xs mt-0.5">
              {{ c.customer_email || '未留邮箱' }} · 最近预约 {{ c.last_booking_at }}
            </div>
          </div>
          <div class="text-right">
            <div class="text-purple-400 font-bold text-lg">{{ c.booking_count }}</div>
            <div class="text-slate-600 text-xs">次预约</div>
          </div>
          <div class="text-slate-500 opacity-0 group-hover:opacity-100 transition-opacity">
            {{ expandedPhone === c.customer_phone ? '收起 ↑' : '展开 ↓' }}
          </div>
        </div>

        <!-- 展开的预约历史 -->
        <div v-if="expandedPhone === c.customer_phone" class="ml-6 border-l border-purple-500/20 pl-6 py-2 space-y-2"
          style="animation: fadeSlideIn 0.25s ease"
        >
          <div v-if="bookingsLoading" class="text-center py-4">
            <div class="inline-block w-6 h-6 border-2 border-purple-500 border-t-transparent rounded-full animate-spin" />
          </div>

          <div v-else-if="bookingList.length === 0" class="text-slate-500 text-sm py-4">
            暂无预约记录
          </div>

          <div v-else v-for="b in bookingList" :key="b.id"
            class="flex items-center gap-4 p-3 rounded-xl bg-white/[0.02]"
          >
            <div class="text-emerald-400 font-mono text-sm w-20">{{ b.book_date }}</div>
            <div class="text-white text-sm flex-1">{{ b.service_name }}</div>
            <span class="text-xs px-2 py-1 rounded-full" :class="statusLabel[b.status]?.cls">
              {{ statusLabel[b.status]?.text }}
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- 分页 -->
    <div v-if="totalPages() > 1" class="flex justify-center gap-2 mt-6">
      <button @click="goPage(page - 1)" :disabled="page <= 1" class="px-3 py-1.5 text-xs rounded-lg bg-white/5 text-slate-400 hover:text-white disabled:opacity-30">上一页</button>
      <span class="px-3 py-1.5 text-xs text-slate-400">{{ page }} / {{ totalPages() }}</span>
      <button @click="goPage(page + 1)" :disabled="page >= totalPages()" class="px-3 py-1.5 text-xs rounded-lg bg-white/5 text-slate-400 hover:text-white disabled:opacity-30">下一页</button>
    </div>
  </div>
</template>
