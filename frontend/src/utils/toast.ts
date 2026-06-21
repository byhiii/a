let toastTimer: ReturnType<typeof setTimeout> | null = null

export function showToast(msg: string, type: "success" | "error" = "success") {
  // 清除之前的 toast，避免堆叠
  if (toastTimer) clearTimeout(toastTimer)
  const existing = document.querySelector(".app-toast")
  if (existing) existing.remove()

  const el = document.createElement("div")
  el.className = "app-toast"
  const bg = type === "success"
    ? "linear-gradient(135deg, #22c55e, #10b981)"
    : "linear-gradient(135deg, #ef4444, #dc2626)"
  el.style.cssText = `
    position: fixed; top: 24px; left: 50%; transform: translateX(-50%);
    background: ${bg}; color: white; padding: 12px 28px; border-radius: 12px;
    font-size: 14px; font-weight: 600; z-index: 9999;
    box-shadow: 0 8px 32px rgba(0,0,0,0.4);
    animation: toastIn 0.3s ease;
  `
  el.textContent = msg
  document.body.appendChild(el)
  toastTimer = setTimeout(() => {
    el.style.opacity = "0"
    el.style.transition = "opacity 0.3s"
    setTimeout(() => el.remove(), 300)
  }, 2500)
}
