<script setup lang="ts">
import { ref, reactive } from "vue"
import { useRouter } from "vue-router"
import { useCustomerStore } from "@/stores/customer"

const router = useRouter()
const store = useCustomerStore()
const loading = ref(false)
const form = reactive({ email: "", password: "" })
const errors = reactive({ email: "", password: "" })

function validate() {
  errors.email = !form.email ? "请输入邮箱" : ""
  errors.password = !form.password ? "请输入密码" : form.password.length < 6 ? "至少6位" : ""
  return !errors.email && !errors.password
}

async function handleLogin() {
  if (!validate()) return
  loading.value = true
  try {
    await store.login({ email: form.email, password: form.password })
    router.replace("/tenants")
  } catch {
    console.error("客户登录失败")
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center relative z-10 px-4">
    <!-- 背景光晕 -->
    <div class="absolute top-1/4 left-1/2 w-[600px] h-[600px] -translate-x-1/2 rounded-full bg-purple-500/10 blur-[120px]" />
    <div class="absolute top-1/2 left-1/3 w-[400px] h-[400px] rounded-full bg-cyan-400/8 blur-[100px]" />

    <!-- 登录卡片 -->
    <div class="glass-card w-full max-w-md p-10 page-enter-active">
      <div class="text-center mb-10">
        <div class="inline-flex w-14 h-14 rounded-2xl bg-gradient-to-br from-emerald-500 to-cyan-400 items-center justify-center text-white text-xl font-bold mb-4 shadow-lg shadow-emerald-500/25">
          👤
        </div>
        <h1 class="text-2xl font-bold text-white mb-1">客户登录</h1>
        <p class="text-slate-500 text-sm">登录后浏览服务并预约</p>
      </div>

      <form @submit.prevent="handleLogin" class="space-y-5">
        <div>
          <label class="block text-xs text-slate-400 mb-1.5 ml-1">邮箱</label>
          <input v-model="form.email" type="email" class="input-field" placeholder="your@email.com" />
          <p v-if="errors.email" class="text-red-400 text-xs mt-1 ml-1">{{ errors.email }}</p>
        </div>
        <div>
          <label class="block text-xs text-slate-400 mb-1.5 ml-1">密码</label>
          <input v-model="form.password" type="password" class="input-field" placeholder="••••••" />
          <p v-if="errors.password" class="text-red-400 text-xs mt-1 ml-1">{{ errors.password }}</p>
        </div>
        <button type="submit" :disabled="loading" class="btn-primary w-full text-center" style="background: linear-gradient(135deg, #10b981, #06b6d4)">
          {{ loading ? "登录中..." : "登 录" }}
        </button>
      </form>

      <p class="text-center text-slate-500 text-sm mt-8">
        还没有账号？<router-link to="/customer/register" class="text-emerald-400 hover:text-emerald-300 font-medium ml-1">立即注册</router-link>
      </p>
      <p class="text-center text-slate-500 text-xs mt-4">
        <router-link to="/login" class="text-slate-600 hover:text-slate-400">我是商家 →</router-link>
      </p>
    </div>
  </div>
</template>
