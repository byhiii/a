<script setup lang="ts">
import { ref, onMounted } from "vue"
import { getSettingsApi, updateSettingsApi, type TenantSettings } from "@/api/settings"
import { showToast } from "@/utils/toast"
import { useUserStore } from "@/stores/user"

const user = useUserStore()
const loading = ref(true)
const saving = ref(false)

const form = ref<TenantSettings>({
  tenant_name: "", slug: "", description: "",
  auto_confirm: false, cancel_before_hours: 24,
  booking_page_title: "", thank_you_message: ""
})

async function fetchSettings() {
  try {
    const res = await getSettingsApi()
    form.value = res.data
  } catch {
    console.error("获取设置失败")
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    await updateSettingsApi(form.value)
    // 更新 store 中的名称
    user.name = form.value.tenant_name
    user.slug = form.value.slug
    showToast("设置已保存", "success")
  } catch {
    console.error("保存设置失败")
  } finally {
    saving.value = false
  }
}

onMounted(fetchSettings)
</script>

<template>
  <div class="p-8 max-w-2xl">
    <div v-if="loading" class="text-center py-12">
      <div class="inline-block w-8 h-8 border-2 border-purple-500 border-t-transparent rounded-full animate-spin" />
    </div>

    <template v-else>
      <!-- 基本信息 -->
      <div class="glass-card p-6 mb-6">
        <h3 class="text-white font-semibold mb-5">🏪 基本信息</h3>
        <div class="space-y-4">
          <div>
            <label class="block text-xs text-slate-400 mb-1.5">店铺名称</label>
            <input v-model="form.tenant_name" class="input-field !py-2.5" placeholder="如：张医生牙科诊所" />
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1.5">预约链接标识</label>
            <div class="flex items-center gap-2">
              <span class="text-slate-600 text-sm">/book/</span>
              <input v-model="form.slug" class="input-field !py-2.5 flex-1" placeholder="dentist" />
            </div>
            <p class="text-slate-600 text-xs mt-1">客户通过此链接访问你的预约页</p>
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1.5">店铺描述</label>
            <textarea v-model="form.description" class="input-field !py-2.5" rows="2" placeholder="一句话介绍你的服务" />
          </div>
        </div>
      </div>

      <!-- 预约规则 -->
      <div class="glass-card p-6 mb-6">
        <h3 class="text-white font-semibold mb-5">⚙️ 预约规则</h3>
        <div class="space-y-4">
          <div class="flex items-center justify-between">
            <div>
              <div class="text-white text-sm">自动确认预约</div>
              <div class="text-slate-500 text-xs mt-0.5">开启后客户预约无需手动确认</div>
            </div>
            <button
              @click="form.auto_confirm = !form.auto_confirm"
              class="relative w-12 h-6 rounded-full transition-colors"
              :class="form.auto_confirm ? 'bg-emerald-500' : 'bg-white/10'"
            >
              <div class="absolute top-0.5 w-5 h-5 rounded-full bg-white transition-all shadow-sm"
                :class="form.auto_confirm ? 'left-6' : 'left-0.5'"
              />
            </button>
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1.5">允许客户提前取消（小时）</label>
            <input v-model.number="form.cancel_before_hours" type="number" min="0" max="168" class="input-field !py-2.5 !w-24" />
            <p class="text-slate-600 text-xs mt-1">0 = 不允许取消，24 = 提前24小时可取消</p>
          </div>
        </div>
      </div>

      <!-- 预约页自定义 -->
      <div class="glass-card p-6 mb-6">
        <h3 class="text-white font-semibold mb-5">🎨 预约页自定义</h3>
        <div class="space-y-4">
          <div>
            <label class="block text-xs text-slate-400 mb-1.5">页面标题</label>
            <input v-model="form.booking_page_title" class="input-field !py-2.5" placeholder="如：欢迎预约张医生" />
          </div>
          <div>
            <label class="block text-xs text-slate-400 mb-1.5">预约成功提示语</label>
            <textarea v-model="form.thank_you_message" class="input-field !py-2.5" rows="2" placeholder="如：预约成功，我们会电话联系您确认时间" />
          </div>
        </div>
      </div>

      <!-- 保存 -->
      <button @click="save" :disabled="saving" class="btn-primary w-full">
        {{ saving ? "保存中..." : "💾 保存设置" }}
      </button>
    </template>
  </div>
</template>
