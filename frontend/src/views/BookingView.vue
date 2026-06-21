<script setup lang="ts">
import { ref, onMounted, computed } from "vue"
import { useRoute } from "vue-router"
import { getPublicPageApi, createPublicBookingApi } from "@/api/booking"
import type { PublicServiceItem } from "@/api/tenant"
import { fmtPrice, fmtDuration } from "@/utils/format"

const route = useRoute()
const slug = computed(() => route.params.slug as string)

const tenant = ref({ name: "", slug: "", services: [] as PublicServiceItem[] })
const loading = ref(true)
const notFound = ref(false)

const selectedService = ref<PublicServiceItem | null>(null)
const form = ref({ name: "", phone: "", email: "", date: "", time: "" })
const submitting = ref(false)
const done = ref(false)
const error = ref("")

async function loadPage() {
  try {
    const res: any = await getPublicPageApi(slug.value)
    tenant.value = res.data
  } catch {
    notFound.value = true
  } finally {
    loading.value = false
  }
}

function selectService(s: PublicServiceItem) {
  selectedService.value = s
  error.value = ""
}

function goBack() {
  selectedService.value = null
  error.value = ""
}

const today = computed(() => new Date().toISOString().slice(0, 10))

const TIME_SLOTS = (() => {
  const slots: string[] = []
  const pad = (n: number) => String(n).padStart(2, "0")
  for (let h = 9; h <= 17; h++) {
    slots.push(`${pad(h)}:00`, `${pad(h)}:30`)
  }
  return slots
})()

async function submit() {
  if (!form.value.name || !form.value.phone || !form.value.email || !form.value.date || !form.value.time) {
    error.value = "请填写完整信息"
    return
  }
  submitting.value = true
  error.value = ""
  try {
    await createPublicBookingApi(slug.value, {
      service_item_id: selectedService.value!.id,
      customer_name: form.value.name,
      customer_phone: form.value.phone,
      customer_email: form.value.email,
      book_date: form.value.date,
      book_time: form.value.time
    })
    done.value = true
  } catch (e: any) {
    error.value = e?.message || "预约失败"
  } finally {
    submitting.value = false
  }
}

onMounted(loadPage)
</script>

<template>
  <div class="min-h-screen relative z-10 py-12 px-4">
    <div class="absolute top-1/3 left-1/2 w-[500px] h-[500px] -translate-x-1/2 rounded-full bg-purple-500/10 blur-[120px]" />

    <!-- 404 -->
    <div v-if="notFound" class="text-center pt-32">
      <div class="text-6xl mb-4">🔗</div>
      <h1 class="text-2xl font-bold text-white mb-2">页面不存在</h1>
      <p class="text-slate-500">该预约链接无效或已失效</p>
    </div>

    <!-- Loading -->
    <div v-else-if="loading" class="text-center pt-32">
      <div class="w-10 h-10 mx-auto border-2 border-purple-500 border-t-transparent rounded-full animate-spin" />
      <p class="text-slate-500 mt-4">加载中...</p>
    </div>

    <!-- 预约成功 -->
    <div v-else-if="done" class="max-w-md mx-auto text-center pt-16">
      <div class="glass-card p-10">
        <div class="text-5xl mb-4">🎉</div>
        <h1 class="text-2xl font-bold text-white mb-2">预约成功！</h1>
        <p class="text-slate-400 mb-6">{{ tenant.name }} 将会确认你的预约</p>
        <div class="text-left bg-white/[0.03] rounded-xl p-5 space-y-2 text-sm">
          <div class="flex justify-between"><span class="text-slate-500">日期</span><span class="text-white">{{ form.date }}</span></div>
          <div class="flex justify-between"><span class="text-slate-500">时间</span><span class="text-white">{{ form.time }}</span></div>
          <div class="flex justify-between"><span class="text-slate-500">姓名</span><span class="text-white">{{ form.name }}</span></div>
          <div class="flex justify-between"><span class="text-slate-500">手机</span><span class="text-white">{{ form.phone }}</span></div>
        </div>
        <button @click="done = false; selectedService = null; form = { name: '', phone: '', email: '', date: '', time: '' }" class="btn-primary w-full !mt-6">再约一个</button>
      </div>
    </div>

    <!-- 主流程 -->
    <div v-else class="max-w-lg mx-auto">
      <div v-if="!selectedService">
        <div class="text-center mb-8">
          <div class="inline-flex w-16 h-16 rounded-2xl bg-gradient-to-br from-purple-500 to-cyan-400 items-center justify-center text-2xl mb-4 shadow-lg shadow-purple-500/25">
            {{ tenant.name.charAt(0) }}
          </div>
          <h1 class="text-2xl font-bold text-white">{{ tenant.name }}</h1>
          <p class="text-slate-500 mt-1">选择你要预约的服务</p>
        </div>

        <div class="space-y-3">
          <div v-for="s in tenant.services" :key="s.id"
            @click="selectService(s)"
            class="glass-card p-5 cursor-pointer group flex items-center gap-4"
          >
            <div class="w-10 h-10 rounded-xl bg-purple-500/10 flex items-center justify-center text-purple-400 text-lg">📋</div>
            <div class="flex-1">
              <div class="text-white font-medium">{{ s.name }}</div>
              <div class="text-slate-500 text-xs mt-0.5">{{ fmtDuration(s.duration_minutes) }} · {{ fmtPrice(s.price) }}</div>
            </div>
            <div class="text-purple-400 opacity-0 group-hover:opacity-100 transition-opacity">→</div>
          </div>
          <div v-if="tenant.services.length === 0" class="glass-card p-8 text-center text-slate-500">
            该商家暂未添加服务
          </div>
        </div>
      </div>

      <div v-else>
        <button @click="goBack" class="text-slate-500 hover:text-white text-sm mb-6 flex items-center gap-1 transition-colors">
          ← 返回选择服务
        </button>

        <div class="glass-card p-6 mb-4">
          <div class="text-white font-semibold mb-1">{{ selectedService.name }}</div>
          <div class="text-slate-500 text-sm">{{ fmtDuration(selectedService.duration_minutes) }} · {{ fmtPrice(selectedService.price) }}</div>
        </div>

        <div class="glass-card p-6 space-y-5">
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-xs text-slate-400 mb-1.5">日期</label>
              <input v-model="form.date" type="date" :min="today" class="input-field !py-2.5" />
            </div>
            <div>
              <label class="block text-xs text-slate-400 mb-1.5">时间</label>
              <select v-model="form.time" class="input-field !py-2.5">
                <option value="">选择时间</option>
                <option v-for="t in TIME_SLOTS" :key="t" :value="t">{{ t }}</option>
              </select>
            </div>
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1.5">你的姓名</label>
            <input v-model="form.name" class="input-field" placeholder="姓名" />
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1.5">手机号</label>
            <input v-model="form.phone" class="input-field" placeholder="手机号" />
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1.5">邮箱</label>
            <input v-model="form.email" type="email" class="input-field" placeholder="your@email.com" />
          </div>
          <p v-if="error" class="text-red-400 text-sm">{{ error }}</p>
          <button @click="submit" :disabled="submitting" class="btn-primary w-full text-center">
            {{ submitting ? "提交中..." : "确认预约" }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
