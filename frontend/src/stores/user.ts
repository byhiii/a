import { defineStore } from "pinia"
import { ref } from "vue"
import { loginApi, type LoginReq } from "@/api/auth"

export const useUserStore = defineStore("user", () => {
  const token = ref(localStorage.getItem("token") || "")
  const name = ref(localStorage.getItem("user_name") || "")
  const email = ref(localStorage.getItem("user_email") || "")
  const slug = ref(localStorage.getItem("user_slug") || "")

  async function login(data: LoginReq) {
    const res = await loginApi(data)
    token.value = res.data.token
    name.value = res.data.name
    email.value = res.data.email
    slug.value = res.data.slug
    localStorage.setItem("token", token.value)
    localStorage.setItem("user_name", name.value)
    localStorage.setItem("user_email", email.value)
    localStorage.setItem("user_slug", slug.value)
  }

  function logout() {
    token.value = ""
    name.value = ""
    email.value = ""
    slug.value = ""
    localStorage.removeItem("token")
    localStorage.removeItem("user_name")
    localStorage.removeItem("user_email")
    localStorage.removeItem("user_slug")
  }

  return { token, name, email, slug, login, logout }
})
