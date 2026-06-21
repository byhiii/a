<script setup lang="ts">
import { ref, computed, onMounted } from "vue"
import { useRoute, useRouter } from "vue-router"
import { getTenantDetailApi, type TenantDetail, type PublicServiceItem } from "@/api/tenant"
import { createBookingApi } from "@/api/customer"
import { createPublicBookingApi } from "@/api/booking"
import { useCustomerStore } from "@/stores/customer"
import { fmtPrice, fmtDuration } from "@/utils/format"

const route = useRoute()
const router = useRouter()
const customerStore = useCustomerStore()

const slug = route.params.slug as string
const detail = ref<TenantDetail | null>(null)
const loading = ref(true)
const submitting = ref(false)

// 步骤：1=选服务 2=选时间填信息 3=完成
const step = ref(1)
const selectedService = ref<PublicServiceItem | null>(null)
const selectedDate = ref("")
const selectedTime = ref("")

// 有时段模拟
const timeSlots = ref<string[]>([])

// 预约表单（客户信息）
const bookForm = ref({
  name: customerStore.name || "",
  phone: customerStore.phone || "",
  email: customerStore.email || "",
  remark: ""
})

onMounted(async () => {
  try {
    const res = await getTenantDetailApi(slug)
    detail.value = res.data
  } catch {
    console.error("获取租户详情失败")
  } finally {
    loading.value = false
  }
})

// 未来 14 天
const nextDays = computed(() => {
  const days: { value: string; label: string; dayOfWeek: string }[] = []
  const dayNames = ["日", "一", "二", "三", "四", "五", "六"]
  const today = new Date()
  for (let i = 0; i < 14; i++) {
    const d = new Date(today)
    d.setDate(d.getDate() + i)
    const iso = d.toISOString().split("T")[0]
    const mm = d.getMonth() + 1
    const dd = d.getDate()
    days.push({
      value: iso,
      label: `${mm}/${dd}`,
      dayOfWeek: dayNames[d.getDay()]
    })
  }
  return days
})

// 选服务
function selectService(svc: PublicServiceItem) {
  selectedService.value = svc
  selectedDate.value = ""
  selectedTime.value = ""
  timeSlots.value = []
  step.value = 2
}

// 选日期后生成时段
function onDateChange(dateVal: string) {
  selectedDate.value = dateVal
  selectedTime.value = ""
  generateTimeSlots(dateVal)
}

// 简单生成时段（按 30 分钟间隔，9:00-18:00）
function generateTimeSlots(dateStr: string) {
  const slots: string[] = []
  const dayOfWeek = new Date(dateStr).getDay() // 0=周日

  // 查该天的工作时间
  const hours = detail.value?.working_hours?.filter(h => h.day_of_week === dayOfWeek && h.is_active) || []

  if (hours.length === 0) {
    // 默认 Mon-Fri 9-18, 周末休息
    if (dayOfWeek === 0 || dayOfWeek === 6) {
      timeSlots.value = []
      return
    }
    for (let h = 9; h < 18; h++) {
      slots.push(`${String(h).padStart(2, "0")}:00`)
      slots.push(`${String(h).padStart(2, "0")}:30`)
    }
  } else {
    for (const wh of hours) {
      const [sh, sm] = wh.start_time.split(":").map(Number)
      const [eh, em] = wh.end_time.split(":").map(Number)
      const startMin = sh * 60 + sm
      const endMin = eh * 60 + em
      for (let m = startMin; m < endMin; m += 30) {
        const hh = String(Math.floor(m / 60)).padStart(2, "0")
        const mm = String(m % 60).padStart(2, "0")
        slots.push(`${hh}:${mm}`)
      }
    }
  }
  timeSlots.value = slots
}

// 提交预约
async function handleBook() {
  if (!selectedService.value || !selectedDate.value || !selectedTime.value) return
  if (!bookForm.value.name || !bookForm.value.phone || !bookForm.value.email) return

  submitting.value = true
  try {
    if (customerStore.isLoggedIn && detail.value) {
      await createBookingApi({
        tenant_id: detail.value.id,
        service_item_id: selectedService.value.id,
        book_date: selectedDate.value,
        book_time: selectedTime.value,
        remark: bookForm.value.remark
      })
    } else if (detail.value) {
      await createPublicBookingApi(slug, {
        service_item_id: selectedService.value.id,
        customer_name: bookForm.value.name,
        customer_phone: bookForm.value.phone,
        customer_email: bookForm.value.email,
        book_date: selectedDate.value,
        book_time: selectedTime.value
      })
    }
    step.value = 3
  } catch {
    // toast 已在拦截器中处理
  } finally {
    submitting.value = false
  }
}

// 返回列表
function backToList() {
  router.push("/tenants")
}
</script>

<template>
  <div class="min-h-screen relative z-10 px-6 py-8 max-w-4xl mx-auto">
    <!-- 加载 -->
    <div v-if="loading" class="text-center py-20">
      <div class="inline-block w-10 h-10 border-2 border-emerald-500 border-t-transparent rounded-full animate-spin" />
      <p class="text-slate-500 mt-4">加载中...</p>
    </div>

    <!-- 无数据 -->
    <div v-else-if="!detail" class="text-center py-20">
      <div class="text-5xl mb-4">😕</div>
      <p class="text-slate-400">服务商不存在</p>
      <button @click="backToList" class="btn-primary mt-6">返回列表</button>
    </div>

    <template v-else>
      <!-- ===== 步骤 1：选服务 ===== -->
      <template v-if="step === 1">
        <!-- 顶栏 -->
        <div class="flex items-center justify-between mb-8">
          <button @click="backToList" class="text-slate-500 hover:text-white transition-colors text-sm">
            ← 返回列表
          </button>
        </div>

        <!-- 商家信息头 -->
        <div class="glass-card p-8 mb-8 relative overflow-hidden">
          <div class="absolute top-0 right-0 w-64 h-64 bg-emerald-500/8 rounded-full blur-3xl -translate-y-1/2 translate-x-1/4" />
          <div class="relative z-10">
            <h1 class="text-3xl font-bold text-white mb-2">{{ detail.name }}</h1>
            <p class="text-slate-400">{{ detail.description }}</p>
            <div class="flex items-center gap-4 mt-4">
              <div class="flex items-center gap-1 px-3 py-1 rounded-full bg-white/5 text-xs text-slate-500">
                📋 {{ detail.services.length }} 项服务
              </div>
              <div class="flex items-center gap-1 px-3 py-1 rounded-full bg-white/5 text-xs text-slate-500">
                🕐 {{ detail.working_hours.length }} 天营业
              </div>
            </div>
          </div>
        </div>

        <!-- 服务选择 -->
        <h2 class="text-lg font-semibold text-white mb-4">选择服务项目</h2>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div
            v-for="svc in detail.services"
            :key="svc.id"
            @click="selectService(svc)"
            class="glass-card p-5 cursor-pointer group hover:-translate-y-1 transition-all duration-300 hover:border-emerald-500/30"
          >
            <div class="flex justify-between items-start mb-2">
              <h3 class="text-white font-semibold group-hover:text-emerald-400 transition-colors">
                {{ svc.name }}
              </h3>
              <span class="text-emerald-400 font-bold text-lg whitespace-nowrap">
                {{ fmtPrice(svc.price) }}
              </span>
            </div>
            <p class="text-slate-500 text-sm mb-3">{{ svc.description }}</p>
            <div class="flex items-center gap-3">
              <span class="text-xs text-slate-600">⏱ {{ fmtDuration(svc.duration_minutes) }}</span>
            </div>
          </div>
        </div>
      </template>

      <!-- ===== 步骤 2：选时间 + 填信息 ===== -->
      <template v-if="step === 2 && selectedService">
        <div class="flex items-center mb-8">
          <button @click="step = 1" class="text-slate-500 hover:text-white transition-colors text-sm">
            ← 返回选服务
          </button>
          <span class="text-slate-600 mx-3">|</span>
          <span class="text-white font-medium">{{ selectedService.name }}</span>
          <span class="text-emerald-400 ml-2 font-bold">¥{{ (selectedService.price / 100).toFixed(0) }}</span>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <!-- 左侧：日期选择 -->
          <div class="glass-card p-6">
            <h3 class="text-white font-semibold mb-4">📅 选择日期</h3>
            <div class="grid grid-cols-4 gap-2">
              <button
                v-for="d in nextDays"
                :key="d.value"
                @click="onDateChange(d.value)"
                class="p-3 rounded-xl text-center transition-all text-sm border"
                :class="selectedDate === d.value
                  ? 'bg-emerald-500/20 border-emerald-500 text-emerald-400 font-medium'
                  : 'bg-white/5 border-white/10 text-slate-400 hover:border-white/20'"
              >
                <div class="text-xs text-slate-500">{{ d.dayOfWeek }}</div>
                <div class="mt-0.5">{{ d.label }}</div>
              </button>
            </div>
          </div>

          <!-- 右侧：时段 + 信息 -->
          <div class="glass-card p-6">
            <h3 class="text-white font-semibold mb-4">🕐 选择时间</h3>

            <!-- 时段网格 -->
            <div v-if="timeSlots.length > 0" class="grid grid-cols-3 gap-2 mb-6">
              <button
                v-for="slot in timeSlots"
                :key="slot"
                @click="selectedTime = slot"
                class="p-2 rounded-lg text-center text-sm border transition-all"
                :class="selectedTime === slot
                  ? 'bg-emerald-500/20 border-emerald-500 text-emerald-400 font-medium'
                  : 'bg-white/5 border-white/10 text-slate-400 hover:border-white/20'"
              >
                {{ slot }}
              </button>
            </div>
            <div v-else-if="selectedDate" class="text-center py-6 text-slate-500 text-sm">
              😴 当天无可用时段（休息日）
            </div>
            <div v-else class="text-center py-6 text-slate-500 text-sm">
              👆 请先选择日期
            </div>

            <!-- 客户信息 -->
            <template v-if="selectedTime">
              <h3 class="text-white font-semibold mb-3 mt-4">📝 预约信息</h3>
              <div class="space-y-3">
                <input v-model="bookForm.name" class="input-field !py-2.5" placeholder="姓名 *" />
                <input v-model="bookForm.phone" class="input-field !py-2.5" placeholder="手机号 *" />
                <input v-model="bookForm.email" class="input-field !py-2.5" placeholder="邮箱 *" />
                <textarea v-model="bookForm.remark" class="input-field !py-2.5" placeholder="备注（选填）" rows="2" />

                <button
                  @click="handleBook"
                  :disabled="submitting || !bookForm.name || !bookForm.phone || !bookForm.email"
                  class="btn-primary w-full text-center"
                  style="background: linear-gradient(135deg, #10b981, #06b6d4)"
                >
                  {{ submitting ? "提交中..." : `确认预约 · ${fmtPrice(selectedService.price)}` }}
                </button>
              </div>
            </template>
          </div>
        </div>
      </template>

      <!-- ===== 步骤 3：完成 ===== -->
      <template v-if="step === 3">
        <div class="glass-card p-12 text-center max-w-lg mx-auto page-enter-active">
          <div class="text-6xl mb-6">🎉</div>
          <h2 class="text-2xl font-bold text-white mb-2">预约成功！</h2>
          <p class="text-slate-400 mb-6">
            {{ detail?.name }} · {{ selectedService?.name }}<br />
            {{ selectedDate }} {{ selectedTime }}
          </p>
          <p class="text-slate-500 text-sm mb-8">请等待商家确认，我们会通过短信/邮件通知您</p>
          <div class="flex gap-4 justify-center">
            <button @click="backToList" class="btn-primary" style="background: linear-gradient(135deg, #10b981, #06b6d4)">
              继续浏览
            </button>
            <router-link v-if="customerStore.isLoggedIn" to="/my-bookings" class="btn-primary">
              📋 查看我的预约
            </router-link>
          </div>
        </div>
      </template>
    </template>
  </div>
</template>
