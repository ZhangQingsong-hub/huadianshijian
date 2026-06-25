import { inject } from 'vue'

export function useConfirm() {
  const confirm = inject('$confirm', null)
  if (!confirm) {
    // Fallback to native confirm if not injected
    return (msg) => Promise.resolve(window.confirm(msg))
  }
  return confirm
}
