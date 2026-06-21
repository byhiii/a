import { defineStore } from "pinia"
import { ref, computed } from "vue"
import { customerLoginApi, type CustomerLoginReq } from "@/api/customer"

export const useCustomerStore = defineStore("customer", () => {
  const token = ref(localStorage.getItem("customer_token") || "")
  const name = ref(localStorage.getItem("customer_name") || "")
  const email = ref(localStorage.getItem("customer_email") || "")
  const phone = ref(localStorage.getItem("customer_phone") || "")

  const isLoggedIn = computed(() => !!token.value)

  async function login(data: CustomerLoginReq) {
    const res = await customerLoginApi(data)
    token.value = res.data.token
    name.value = res.data.name
    email.value = res.data.email
    phone.value = res.data.phone
    localStorage.setItem("customer_token", token.value)
    localStorage.setItem("customer_name", name.value)
    localStorage.setItem("customer_email", email.value)
    localStorage.setItem("customer_phone", phone.value)
  }

  function logout() {
    token.value = ""
    name.value = ""
    email.value = ""
    phone.value = ""
    localStorage.removeItem("customer_token")
    localStorage.removeItem("customer_name")
    localStorage.removeItem("customer_email")
    localStorage.removeItem("customer_phone")
  }

  return { token, name, email, phone, isLoggedIn, login, logout }
})
