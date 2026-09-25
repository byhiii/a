<script setup lang="ts">
import { ref, onMounted, reactive } from "vue"
import { getServicesApi, createServiceApi, updateServiceApi, deleteServiceApi, type ServiceItem } from "@/api/service"
import { fmtPrice, fmtDuration } from "@/utils/format"

const list = ref<ServiceItem[]>([])
const loading = ref(false)
const showModal = ref(false)
const editId = ref(0)
const form = reactive({ name: "", description: "", duration_minutes: 30, price: 0 })
const submitting = ref(false)

async function fetchServices() {
  loading.value = true
  try {
    const r = await getServicesApi()
    list.value = r.data.list
  } catch {
    console.error("获取服务列表失败")
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editId.value = 0; form.name = ""; form.description = ""; form.duration_minutes = 30; form.price = 0; showModal.value = true
}

function openEdit(item: ServiceItem) {
  editId.value = item.id; form.name = item.name; form.description = item.description
  form.duration_minutes = item.duration_minutes; form.price = item.price; showModal.value = true
}

async function submit() {
  submitting.value = true
  try {
    const data: any = { ...form, is_active: true, price: Number(form.price) }
    if (editId.value) await updateServiceApi(editId.value, data)
    else await createServiceApi(data)
    showModal.value = false; fetchServices()
  } catch {
    console.error("保存服务失败")
  } finally {
    submitting.value = false
  }
}

async function del(id: number) {
  if (!confirm("确定删除？")) return
  // 这里原先写的是 fetch()，但本组件没有名为 fetch 的函数（应为 fetchServices），
  // 导致删除成功后列表不会刷新，且 vue-tsc 类型检查直接报错使 npm run build 失败。
  try { await deleteServiceApi(id); fetchServices() }
  catch { /* toast */ }
}

onMounted(fetchServices)
</script>

<template>
  <div class="p-8">
    <div class="flex justify-between items-center mb-6">
      <div class="text-slate-400 text-sm">共 {{ list.length }} 个服务</div>
      <button @click="openCreate" class="btn-primary !py-2 !px-5 !text-sm">+ 新增服务</button>
    </div>

    <div v-if="list.length === 0 && !loading" class="glass-card p-16 text-center text-slate-500">
      暂无服务项目，点击上方按钮创建
    </div>

    <div class="grid gap-3">
      <div v-for="item in list" :key="item.id"
        class="glass-card p-5 flex items-center gap-4 group"
      >
        <div class="w-10 h-10 rounded-xl flex items-center justify-center text-sm font-bold"
          :class="item.is_active ? 'bg-purple-500/10 text-purple-400' : 'bg-white/5 text-slate-600'"
        >
          {{ item.name.charAt(0) }}
        </div>
        <div class="flex-1 min-w-0">
          <div class="flex items-center gap-2">
            <span class="text-white font-medium">{{ item.name }}</span>
            <span :class="item.is_active ? 'text-green-400' : 'text-slate-600'" class="text-xs px-2 py-0.5 rounded-full bg-white/5">
              {{ item.is_active ? '启用' : '停用' }}
            </span>
          </div>
          <div class="text-slate-500 text-xs mt-0.5">{{ item.description || "无描述" }}</div>
        </div>
        <div class="text-slate-400 text-sm">{{ fmtDuration(item.duration_minutes) }}</div>
        <div class="text-purple-400 font-semibold text-sm w-20 text-right">{{ fmtPrice(item.price) }}</div>
        <div class="flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
          <button @click="openEdit(item)" class="px-3 py-1.5 text-xs rounded-lg bg-white/5 text-slate-400 hover:text-white hover:bg-white/10 transition-colors">编辑</button>
          <button @click="del(item.id)" class="px-3 py-1.5 text-xs rounded-lg bg-white/5 text-slate-400 hover:text-red-400 hover:bg-red-500/10 transition-colors">删除</button>
        </div>
      </div>
    </div>

    <!-- Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="showModal = false"
      >
        <div class="glass-card w-full max-w-lg p-8 bg-[#0c0c1a]">
          <h3 class="text-lg font-bold text-white mb-6">{{ editId ? "编辑" : "新增" }}服务</h3>
          <div class="space-y-4">
            <div>
              <label class="block text-xs text-slate-400 mb-1">名称</label>
              <input v-model="form.name" class="input-field" placeholder="如：超声波洗牙" />
            </div>
            <div>
              <label class="block text-xs text-slate-400 mb-1">描述</label>
              <textarea v-model="form.description" class="input-field h-20" placeholder="服务描述（可选）" />
            </div>
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-xs text-slate-400 mb-1">时长（分钟）</label>
                <input v-model.number="form.duration_minutes" type="number" class="input-field" min="5" max="480" />
              </div>
              <div>
                <label class="block text-xs text-slate-400 mb-1">价格（分）</label>
                <input v-model.number="form.price" type="number" class="input-field" placeholder="20000 = ¥200" />
              </div>
            </div>
          </div>
          <div class="flex justify-end gap-3 mt-6">
            <button @click="showModal = false" class="px-5 py-2.5 text-slate-400 hover:text-white rounded-xl hover:bg-white/5 transition-colors text-sm">取消</button>
            <button @click="submit" :disabled="submitting" class="btn-primary !py-2.5 !px-6 !text-sm !rounded-xl">
              {{ submitting ? "保存中..." : "保存" }}
            </button>
          </div>
        </div>
        <div class="fixed inset-0 bg-black/60 -z-10" />
      </div>
    </Teleport>
  </div>
</template>
