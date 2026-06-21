<script setup lang="ts">
import { ref, reactive } from "vue"
import { useRouter } from "vue-router"
import { registerApi } from "@/api/auth"
import { showToast } from "@/utils/toast"

const router = useRouter()
const loading = ref(false)
const form = reactive({ name: "", email: "", password: "", slug: "" })
const errors = reactive({ name: "", email: "", password: "", slug: "" })

function validate() {
  errors.name = !form.name ? "请输入名称" : form.name.length < 2 ? "至少2个字符" : ""
  errors.slug = !form.slug ? "请输入链接标识" : form.slug.length < 4 ? "至少4个字符" : ""
  errors.email = !form.email ? "请输入邮箱" : ""
  errors.password = !form.password ? "请输入密码" : form.password.length < 6 ? "至少6位" : ""
  return !errors.name && !errors.slug && !errors.email && !errors.password
}

async function handleRegister() {
  if (!validate()) return
  loading.value = true
  try {
    await registerApi({ ...form })
    showToast("注册成功！即将跳转登录页", "success")
    setTimeout(() => router.push("/login"), 1000)
  } catch {
    console.error("注册失败")
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center relative z-10 px-4 py-10">
    <div class="absolute top-1/4 left-1/2 w-[600px] h-[600px] -translate-x-1/2 rounded-full bg-purple-500/10 blur-[120px]" />
    <div class="glass-card w-full max-w-md p-10 page-enter-active">
      <div class="text-center mb-8">
        <h1 class="text-2xl font-bold text-white mb-1">创建账号</h1>
        <p class="text-slate-500 text-sm">注册后即可创建预约页面</p>
      </div>

      <form @submit.prevent="handleRegister" class="space-y-4">
        <div>
          <label class="block text-xs text-slate-400 mb-1.5 ml-1">名称（如 张医生牙科诊所）</label>
          <input v-model="form.name" class="input-field" placeholder="你的品牌名称" />
          <p v-if="errors.name" class="text-red-400 text-xs mt-1 ml-1">{{ errors.name }}</p>
        </div>
        <div>
          <label class="block text-xs text-slate-400 mb-1.5 ml-1">预约链接标识</label>
          <div class="flex items-center input-field !p-0 overflow-hidden">
            <span class="pl-4 pr-2 text-slate-500 text-sm bg-white/[0.02] h-full flex items-center">/book/</span>
            <input v-model="form.slug" class="flex-1 bg-transparent outline-none text-white px-3 py-3.5" placeholder="your-name" />
          </div>
          <p v-if="errors.slug" class="text-red-400 text-xs mt-1 ml-1">{{ errors.slug }}</p>
        </div>
        <div>
          <label class="block text-xs text-slate-400 mb-1.5 ml-1">邮箱</label>
          <input v-model="form.email" type="email" class="input-field" placeholder="your@email.com" />
          <p v-if="errors.email" class="text-red-400 text-xs mt-1 ml-1">{{ errors.email }}</p>
        </div>
        <div>
          <label class="block text-xs text-slate-400 mb-1.5 ml-1">密码（至少6位）</label>
          <input v-model="form.password" type="password" class="input-field" placeholder="••••••" />
          <p v-if="errors.password" class="text-red-400 text-xs mt-1 ml-1">{{ errors.password }}</p>
        </div>
        <button type="submit" :disabled="loading" class="btn-primary w-full text-center !mt-6">
          {{ loading ? "注册中..." : "注 册" }}
        </button>
      </form>

      <p class="text-center text-slate-500 text-sm mt-6">
        已有账号？<router-link to="/login" class="text-purple-400 hover:text-purple-300 font-medium">立即登录</router-link>
      </p>
      <p class="text-center text-slate-500 text-xs mt-4">
        <router-link to="/customer/login" class="text-slate-600 hover:text-slate-400">我是客户，浏览服务 →</router-link>
      </p>
    </div>
  </div>
</template>
