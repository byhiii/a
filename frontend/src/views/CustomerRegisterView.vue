<script setup lang="ts">
import { ref, reactive } from "vue"
import { useRouter } from "vue-router"
import { customerRegisterApi } from "@/api/customer"

const router = useRouter()
const loading = ref(false)
const form = reactive({ name: "", email: "", password: "", phone: "" })
const errors = reactive({ name: "", email: "", password: "" })

function validate() {
  errors.name = !form.name ? "请输入姓名" : ""
  errors.email = !form.email ? "请输入邮箱" : ""
  errors.password = !form.password ? "请输入密码" : form.password.length < 6 ? "至少6位" : ""
  return !errors.name && !errors.email && !errors.password
}

async function handleRegister() {
  if (!validate()) return
  loading.value = true
  try {
    await customerRegisterApi(form)
    router.push("/customer/login")
  } catch { /* toast in interceptor */ }
  finally { loading.value = false }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center relative z-10 px-4">
    <div class="absolute top-1/4 left-1/2 w-[600px] h-[600px] -translate-x-1/2 rounded-full bg-emerald-500/10 blur-[120px]" />
    <div class="absolute top-1/2 left-1/3 w-[400px] h-[400px] rounded-full bg-cyan-400/8 blur-[100px]" />

    <div class="glass-card w-full max-w-md p-10 page-enter-active">
      <div class="text-center mb-10">
        <div class="inline-flex w-14 h-14 rounded-2xl bg-gradient-to-br from-emerald-500 to-cyan-400 items-center justify-center text-white text-xl font-bold mb-4 shadow-lg shadow-emerald-500/25">
          ✨
        </div>
        <h1 class="text-2xl font-bold text-white mb-1">创建客户账号</h1>
        <p class="text-slate-500 text-sm">注册后即可预约服务</p>
      </div>

      <form @submit.prevent="handleRegister" class="space-y-4">
        <div>
          <label class="block text-xs text-slate-400 mb-1.5 ml-1">姓名</label>
          <input v-model="form.name" type="text" class="input-field" placeholder="你的姓名" />
          <p v-if="errors.name" class="text-red-400 text-xs mt-1 ml-1">{{ errors.name }}</p>
        </div>
        <div>
          <label class="block text-xs text-slate-400 mb-1.5 ml-1">邮箱</label>
          <input v-model="form.email" type="email" class="input-field" placeholder="your@email.com" />
          <p v-if="errors.email" class="text-red-400 text-xs mt-1 ml-1">{{ errors.email }}</p>
        </div>
        <div>
          <label class="block text-xs text-slate-400 mb-1.5 ml-1">手机号 <span class="text-slate-600">(选填)</span></label>
          <input v-model="form.phone" type="tel" class="input-field" placeholder="13800000000" />
        </div>
        <div>
          <label class="block text-xs text-slate-400 mb-1.5 ml-1">密码</label>
          <input v-model="form.password" type="password" class="input-field" placeholder="至少6位" />
          <p v-if="errors.password" class="text-red-400 text-xs mt-1 ml-1">{{ errors.password }}</p>
        </div>
        <button type="submit" :disabled="loading" class="btn-primary w-full text-center" style="background: linear-gradient(135deg, #10b981, #06b6d4)">
          {{ loading ? "注册中..." : "注 册" }}
        </button>
      </form>

      <p class="text-center text-slate-500 text-sm mt-8">
        已有账号？<router-link to="/customer/login" class="text-emerald-400 hover:text-emerald-300 font-medium ml-1">立即登录</router-link>
      </p>
    </div>
  </div>
</template>
