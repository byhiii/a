<script setup lang="ts">
import { ref, reactive, onMounted } from "vue"
import {
  getBookingsApi, getBookingDetailApi,
  updateBookingStatusApi, batchUpdateStatusApi,
  type BookingListItem, type BookingDetail
} from "@/api/booking-mgmt"
import { getServicesApi, type ServiceItem } from "@/api/service"
import { showToast } from "@/utils/toast"
import { fmtPrice, fmtDuration } from "@/utils/format"

const list = ref<BookingListItem[]>([])
const total = ref(0)
const loading = ref(false)
const detail = ref<BookingDetail | null>(null)
const detailLoading = ref(false)
const showDrawer = ref(false)
const selectedIds = ref<number[]>([])
const services = ref<ServiceItem[]>([])

const filters = reactive({
  page: 1, size: 15,
  status: "", service_id: 0,
  date_from: "", date_to: "",
  search: ""
})

const statusOptions = [
  { value: "", label: "全部状态" },
  { value: "pending", label: "待确认" },
  { value: "confirmed", label: "已确认" },
  { value: "completed", label: "已完成" },
  { value: "cancelled", label: "已取消" },
  { value: "no_show", label: "未到" },
]

const statusLabel: Record<string, { text: string; cls: string }> = {
  pending:   { text: "待确认", cls: "bg-yellow-500/10 text-yellow-400" },
  confirmed: { text: "已确认", cls: "bg-green-500/10 text-green-400" },
  completed: { text: "已完成", cls: "bg-blue-500/10 text-blue-400" },
  cancelled: { text: "已取消", cls: "bg-slate-500/10 text-slate-400" },
  no_show:   { text: "未到",   cls: "bg-red-500/10 text-red-400" },
}

const totalPages = () => Math.ceil(total.value / filters.size)

async function fetchList() {
  loading.value = true
  try {
    const res = await getBookingsApi({ ...filters })
    list.value = res.data.list
    total.value = res.data.total
    selectedIds.value = []
  } catch {
    console.error("获取预约列表失败")
  } finally {
    loading.value = false
  }
}

async function openDetail(id: number) {
  detailLoading.value = true; showDrawer.value = true
  try {
    const res = await getBookingDetailApi(id)
    detail.value = res.data
  } catch {
    console.error("获取详情失败")
  } finally {
    detailLoading.value = false
  }
}

async function updateStatus(id: number, status: string, cancelReason?: string) {
  try {
    await updateBookingStatusApi(id, { status, cancel_reason: cancelReason })
    showToast("状态更新成功", "success")
    showDrawer.value = false
    await fetchList()
  } catch {
    console.error("更新状态失败")
  }
}

async function batchUpdate(status: string) {
  if (selectedIds.value.length === 0) return
  try {
    await batchUpdateStatusApi({ ids: selectedIds.value, status })
    showToast(`已批量${statusLabel[status]?.text || status}`, "success")
    await fetchList()
  } catch {
    console.error("批量操作失败")
  }
}

function toggleSelect(id: number) {
  const idx = selectedIds.value.indexOf(id)
  if (idx >= 0) selectedIds.value.splice(idx, 1)
  else selectedIds.value.push(id)
}

function toggleAll() {
  if (selectedIds.value.length === list.value.length) selectedIds.value = []
  else selectedIds.value = list.value.map(b => b.id)
}

function goPage(p: number) {
  if (p < 1 || p > totalPages()) return
  filters.page = p
  fetchList()
}

onMounted(async () => {
  // 加载服务列表供筛选
  try { const r = await getServicesApi(); services.value = r.data.list } catch {}
  await fetchList()
})
</script>

<template>
  <div class="p-8">
    <!-- 筛选栏 -->
    <div class="glass-card p-4 mb-6">
      <div class="flex flex-wrap gap-3 items-center">
        <input v-model="filters.search" @keyup.enter="filters.page = 1; fetchList()" placeholder="🔍 搜索客户名/手机号" class="input-field !py-2 !w-48 !text-sm" />
        <select v-model="filters.status" @change="filters.page = 1; fetchList()" class="input-field !py-2 !w-28 !text-sm bg-[#0c0c1a]">
          <option v-for="o in statusOptions" :key="o.value" :value="o.value">{{ o.label }}</option>
        </select>
        <select v-model="filters.service_id" @change="filters.page = 1; fetchList()" class="input-field !py-2 !w-36 !text-sm bg-[#0c0c1a]">
          <option :value="0">全部服务</option>
          <option v-for="s in services" :key="s.id" :value="s.id">{{ s.name }}</option>
        </select>
        <input v-model="filters.date_from" type="date" @change="filters.page = 1; fetchList()" class="input-field !py-2 !w-36 !text-sm" />
        <span class="text-slate-600 text-xs">至</span>
        <input v-model="filters.date_to" type="date" @change="filters.page = 1; fetchList()" class="input-field !py-2 !w-36 !text-sm" />
        <button @click="filters.page = 1; fetchList()" class="btn-primary !py-2 !px-5 !text-sm">搜索</button>
        <span class="text-slate-600 text-xs ml-auto">{{ total }} 条记录</span>
      </div>

      <!-- 批量操作栏 -->
      <div v-if="selectedIds.length > 0" class="flex items-center gap-3 mt-4 pt-4 border-t border-white/5">
        <span class="text-sm text-slate-400">已选 {{ selectedIds.length }} 项</span>
        <button @click="batchUpdate('confirmed')" class="px-3 py-1.5 text-xs rounded-lg bg-green-500/10 text-green-400 hover:bg-green-500/20">批量确认</button>
        <button @click="batchUpdate('completed')" class="px-3 py-1.5 text-xs rounded-lg bg-blue-500/10 text-blue-400 hover:bg-blue-500/20">批量完成</button>
        <button @click="batchUpdate('cancelled')" class="px-3 py-1.5 text-xs rounded-lg bg-red-500/10 text-red-400 hover:bg-red-500/20">批量取消</button>
      </div>
    </div>

    <!-- 列表 -->
    <div v-if="loading" class="text-center py-12">
      <div class="inline-block w-8 h-8 border-2 border-purple-500 border-t-transparent rounded-full animate-spin" />
    </div>

    <div v-else-if="list.length === 0" class="glass-card p-16 text-center text-slate-500">
      暂无预约记录
    </div>

    <div v-else class="space-y-2">
      <!-- 表头 -->
      <div class="flex items-center gap-3 px-4 py-2 text-xs text-slate-600">
        <div class="w-6"><input type="checkbox" :checked="selectedIds.length === list.length" @change="toggleAll" /></div>
        <div class="flex-1">客户</div>
        <div class="w-24">服务</div>
        <div class="w-24 text-center">日期</div>
        <div class="w-16 text-center">时间</div>
        <div class="w-20 text-center">状态</div>
        <div class="w-40 text-right">操作</div>
      </div>

      <div v-for="b in list" :key="b.id"
        class="flex items-center gap-3 px-4 py-3 rounded-xl bg-white/[0.02] hover:bg-white/[0.05] transition-colors"
      >
        <div class="w-6"><input type="checkbox" :checked="selectedIds.includes(b.id)" @change="toggleSelect(b.id)" /></div>
        <div class="flex-1 min-w-0">
          <div class="text-white text-sm font-medium truncate">{{ b.customer_name }}</div>
          <div class="text-slate-500 text-xs">{{ b.customer_phone }}</div>
        </div>
        <div class="w-24 text-slate-400 text-sm truncate">{{ b.service_name }}</div>
        <div class="w-24 text-center text-slate-400 text-sm">{{ b.book_date }}</div>
        <div class="w-16 text-center text-emerald-400 font-mono text-sm">{{ b.book_time }}</div>
        <div class="w-20 flex justify-center">
          <span class="text-xs px-2 py-1 rounded-full" :class="statusLabel[b.status]?.cls">{{ statusLabel[b.status]?.text }}</span>
        </div>
        <div class="w-40 flex justify-end gap-1.5">
          <button @click="openDetail(b.id)" class="px-2.5 py-1.5 text-xs rounded-lg bg-white/5 text-slate-400 hover:text-white hover:bg-white/10">详情</button>
          <button v-if="b.status === 'pending'" @click="updateStatus(b.id, 'confirmed')" class="px-2.5 py-1.5 text-xs rounded-lg bg-green-500/10 text-green-400 hover:bg-green-500/20">确认</button>
          <button v-if="b.status === 'confirmed'" @click="updateStatus(b.id, 'completed')" class="px-2.5 py-1.5 text-xs rounded-lg bg-blue-500/10 text-blue-400 hover:bg-blue-500/20">完成</button>
          <button v-if="b.status === 'pending' || b.status === 'confirmed'" @click="updateStatus(b.id, 'cancelled')" class="px-2.5 py-1.5 text-xs rounded-lg bg-red-500/10 text-red-400 hover:bg-red-500/20">取消</button>
        </div>
      </div>
    </div>

    <!-- 分页 -->
    <div v-if="totalPages() > 1" class="flex justify-center gap-2 mt-6">
      <button @click="goPage(filters.page - 1)" :disabled="filters.page <= 1" class="px-3 py-1.5 text-xs rounded-lg bg-white/5 text-slate-400 hover:text-white disabled:opacity-30">上一页</button>
      <span class="px-3 py-1.5 text-xs text-slate-400">{{ filters.page }} / {{ totalPages() }}</span>
      <button @click="goPage(filters.page + 1)" :disabled="filters.page >= totalPages()" class="px-3 py-1.5 text-xs rounded-lg bg-white/5 text-slate-400 hover:text-white disabled:opacity-30">下一页</button>
    </div>

    <!-- 详情抽屉 -->
    <Teleport to="body">
      <div v-if="showDrawer" class="fixed inset-0 z-50 flex justify-end" @click.self="showDrawer = false">
        <div class="fixed inset-0 bg-black/60" />
        <div class="relative w-full max-w-md h-full overflow-auto bg-[#0c0c1a] border-l border-white/10 p-6 shadow-2xl"
          style="animation: fadeSlideIn 0.3s ease"
        >
          <div class="flex justify-between items-center mb-6">
            <h3 class="text-lg font-bold text-white">预约详情</h3>
            <button @click="showDrawer = false" class="text-slate-500 hover:text-white text-xl">✕</button>
          </div>

          <div v-if="detailLoading" class="text-center py-12">
            <div class="inline-block w-8 h-8 border-2 border-purple-500 border-t-transparent rounded-full animate-spin" />
          </div>

          <div v-else-if="detail" class="space-y-5">
            <div class="flex items-center gap-2">
              <span class="text-xs px-2 py-1 rounded-full" :class="statusLabel[detail.status]?.cls">{{ statusLabel[detail.status]?.text }}</span>
            </div>

            <div class="grid grid-cols-2 gap-3 text-sm">
              <div><span class="text-slate-500 block text-xs mb-0.5">客户</span><span class="text-white">{{ detail.customer_name }}</span></div>
              <div><span class="text-slate-500 block text-xs mb-0.5">手机</span><span class="text-white">{{ detail.customer_phone }}</span></div>
              <div><span class="text-slate-500 block text-xs mb-0.5">邮箱</span><span class="text-white">{{ detail.customer_email }}</span></div>
              <div><span class="text-slate-500 block text-xs mb-0.5">服务</span><span class="text-white">{{ detail.service_name }}</span></div>
              <div><span class="text-slate-500 block text-xs mb-0.5">时长</span><span class="text-white">{{ fmtDuration(detail.service_duration) }}</span></div>
              <div><span class="text-slate-500 block text-xs mb-0.5">价格</span><span class="text-white">{{ fmtPrice(detail.service_price) }}</span></div>
              <div><span class="text-slate-500 block text-xs mb-0.5">日期</span><span class="text-white">{{ detail.book_date }}</span></div>
              <div><span class="text-slate-500 block text-xs mb-0.5">时间</span><span class="text-white">{{ detail.book_time }}</span></div>
            </div>

            <div v-if="detail.remark">
              <span class="text-slate-500 block text-xs mb-0.5">备注</span>
              <p class="text-white text-sm bg-white/[0.03] rounded-lg p-3">{{ detail.remark }}</p>
            </div>
            <div v-if="detail.cancel_reason">
              <span class="text-slate-500 block text-xs mb-0.5">取消原因</span>
              <p class="text-red-400 text-sm bg-red-500/5 rounded-lg p-3">{{ detail.cancel_reason }}</p>
            </div>

            <div>
              <span class="text-slate-500 block text-xs mb-0.5">创建时间</span>
              <span class="text-white text-sm">{{ detail.created_at }}</span>
            </div>

            <!-- 操作按钮 -->
            <div class="flex gap-3 pt-4 border-t border-white/10">
              <button v-if="detail.status === 'pending'"
                @click="updateStatus(detail.id, 'confirmed')"
                class="flex-1 py-2 text-sm rounded-lg bg-green-500/10 text-green-400 hover:bg-green-500/20 transition-colors font-medium"
              >
                ✅ 确认预约
              </button>
              <button v-if="detail.status === 'confirmed'"
                @click="updateStatus(detail.id, 'completed')"
                class="flex-1 py-2 text-sm rounded-lg bg-blue-500/10 text-blue-400 hover:bg-blue-500/20 transition-colors font-medium"
              >
                ✅ 标记完成
              </button>
              <button v-if="detail.status === 'confirmed'"
                @click="updateStatus(detail.id, 'no_show')"
                class="flex-1 py-2 text-sm rounded-lg bg-red-500/10 text-red-400 hover:bg-red-500/20 transition-colors font-medium"
              >
                ❌ 未到
              </button>
              <button v-if="detail.status === 'pending' || detail.status === 'confirmed'"
                @click="updateStatus(detail.id, 'cancelled', '商家取消')"
                class="flex-1 py-2 text-sm rounded-lg bg-red-500/10 text-red-400 hover:bg-red-500/20 transition-colors font-medium"
              >
                ❌ 取消预约
              </button>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
