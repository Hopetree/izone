import { ref, onBeforeUnmount } from 'vue'

export function useNotice() {
  const notice = ref('')
  let timer = null

  function showNotice(message, duration = 1800) {
    notice.value = message
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => {
      notice.value = ''
      timer = null
    }, duration)
  }

  onBeforeUnmount(() => {
    if (timer) clearTimeout(timer)
  })

  return { notice, showNotice }
}
