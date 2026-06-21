<script setup lang="ts">
import { ref, onMounted } from "vue"
import { getWorkingHoursApi, setWorkingHoursApi, deleteWorkingHoursApi, type WorkingHours } from "@/api/working-hours"
import { showToast } from "@/utils/toast"

const schedule = ref<WorkingHours[]>([])
const days = [
  { v: 1, label: "周一", emoji: "📅" },
  { v: 2, label: "周二", emoji: "📅" },
  { v: 3, label: "周三", emoji: "📅" },
  { v: 4, label: "周四", emoji: "📅" },
  { v: 5, label: "周五", emoji: "💼" },
  { v: 6, label: "周六", emoji: "🎉" },
  { v: 0, label: "周日", emoji: "🏖️" },
]

const editDay = ref(-1)
const start = ref("09:00")
const end = ref("18:00")
const saving = ref(false)

function getDay(d: number) { return schedule.value.find(s => s.day_of_week === d) }

function startEdit(d: number) {
  const exist = getDay(d)
  start.value = exist?.start_time || "09:00"
  end.value = exist?.end_time || "18:00"
  editDay.value = d
}

async function save(d: number) {
  if (start.value >= end.value) {
    showToast("开始时间必须早于结束时间", "error")
    return
  }
  saving.value = true
  try {
    await setWorkingHoursApi({ day_of_week: d, start_time: start.value, end_time: end.value })
    editDay.value = -1
    await fetchSchedule()
  } catch {
    console.error("保存工作时间失败")
  } finally {
    saving.value = false
  }
}

async function remove(d: number) {
  if (!confirm("确定清除？")) return
  try {
    await deleteWorkingHoursApi(d)
    await fetchSchedule()
  } catch {
    console.error("删除工作时间失败")
  }
}

async function fetchSchedule() {
  try {
    const r = await getWorkingHoursApi()
    schedule.value = r.data.list
  } catch {
    console.error("获取工作时间失败")
  }
}

onMounted(fetchSchedule)
</script>

<template>
  <div class="p-8">
    <div class="flex justify-between items-center mb-6">
      <p class="text-slate-400 text-sm">配置你每周可预约的时间段</p>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
      <div v-for="day in days" :key="day.v"
        class="glass-card p-5 transition-all"
        :class="{
          'border-purple-500/50 shadow-lg shadow-purple-500/10': editDay === day.v,
          'border-l-2 border-l-green-500': !!getDay(day.v) && editDay !== day.v
        }"
      >
        <div class="flex justify-between items-center mb-4">
          <div class="flex items-center gap-2">
            <span class="text-lg">{{ day.emoji }}</span>
            <span class="text-white font-semibold">{{ day.label }}</span>
          </div>
          <span v-if="getDay(day.v)" class="text-xs px-2 py-1 rounded-full bg-green-500/10 text-green-400 font-mono">
            {{ getDay(day.v)!.start_time }} - {{ getDay(day.v)!.end_time }}
          </span>
          <span v-else class="text-xs text-slate-600">未设置</span>
        </div>

        <div v-if="editDay === day.v" class="space-y-3 pb-3">
          <div class="flex items-center gap-2">
            <input type="time" v-model="start" class="input-field flex-1 !py-2" />
            <span class="text-slate-600">至</span>
            <input type="time" v-model="end" class="input-field flex-1 !py-2" />
          </div>
          <div class="flex gap-2">
            <button @click="editDay = -1" class="flex-1 py-2 text-xs text-slate-400 hover:text-white rounded-lg hover:bg-white/5 transition-colors">取消</button>
            <button @click="save(day.v)" :disabled="saving" class="flex-1 py-2 text-xs rounded-lg bg-purple-500 text-white font-medium hover:bg-purple-400 transition-colors">保存</button>
          </div>
        </div>

        <div class="flex gap-2">
          <button @click="startEdit(day.v)"
            class="flex-1 py-2 text-xs rounded-lg transition-colors"
            :class="getDay(day.v) ? 'bg-white/5 text-slate-400 hover:text-white hover:bg-white/10' : 'bg-purple-500/10 text-purple-400 hover:bg-purple-500/20'"
          >
            {{ getDay(day.v) ? "修改" : "设置" }}
          </button>
          <button v-if="getDay(day.v)" @click="remove(day.v)"
            class="py-2 px-3 text-xs rounded-lg bg-white/5 text-slate-500 hover:text-red-400 hover:bg-red-500/10 transition-colors"
          >
            清除
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
