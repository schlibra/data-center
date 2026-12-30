import { reactive, ref } from 'vue'

/* ---------------- message ---------------- */

const messageQueue = []
export const currentMessage = ref(null)
let messageTimer = null

function nextMessage() {
  if (currentMessage.value || messageQueue.length === 0) return
  currentMessage.value = messageQueue.shift()
  clearTimeout(messageTimer)
  messageTimer = setTimeout(() => closeMessage(), currentMessage.value.duration)
}

export function closeMessage() {
  clearTimeout(messageTimer)
  if (!currentMessage.value) return
  currentMessage.value = null
  messageTimer = setTimeout(nextMessage, 160)
}

function pushMessage(type, text, options = {}) {
  messageQueue.push({ type, text, duration: options.duration ?? 3000 })
  nextMessage()
}

const message = {
  success: (text, options) => pushMessage('success', text, options),
  error: (text, options) => pushMessage('error', text, options),
  warning: (text, options) => pushMessage('warning', text, options),
  info: (text, options) => pushMessage('info', text, options),
}

export function useMessage() {
  return message
}

/* ---------------- dialog ---------------- */

export const dialogState = reactive({
  show: false,
  type: 'info',
  title: '',
  content: '',
  positiveText: '',
  negativeText: '',
  positiveColor: 'primary',
  loading: false,
})

let dialogOptions = null

function openDialog(type, options = {}) {
  dialogOptions = options
  dialogState.type = type
  dialogState.title = options.title ?? ''
  dialogState.content = options.content ?? ''
  dialogState.positiveText = options.positiveText ?? ''
  dialogState.negativeText = options.negativeText ?? ''
  dialogState.positiveColor = options.positiveButtonProps?.type ?? (type === 'error' ? 'error' : 'primary')
  dialogState.loading = false
  dialogState.show = true
}

function createDialog() {
  return {
    info: (options) => openDialog('info', options),
    success: (options) => openDialog('success', options),
    warning: (options) => openDialog('warning', options),
    error: (options) => openDialog('error', options),
  }
}

export function useDialog() {
  return createDialog()
}

export async function dialogPositive() {
  const options = dialogOptions
  if (!options) return
  const handler = options.onPositiveClick
  if (!handler) {
    dialogState.show = false
    return
  }
  dialogState.loading = true
  try {
    await handler()
  } finally {
    // 回调中可能又弹出了新弹窗，此时不要关闭新弹窗
    if (dialogOptions === options) {
      dialogState.loading = false
      dialogState.show = false
    }
  }
}

export function dialogNegative() {
  const options = dialogOptions
  dialogState.show = false
  options?.onNegativeClick?.()
}

export function dialogClose() {
  const options = dialogOptions
  dialogState.show = false
  options?.onClose?.()
}

/* ---------------- loading bar ---------------- */

export const loadingState = reactive({ active: false, error: false })
let loadingTimer = null

export function useLoadingBar() {
  return {
    start() {
      clearTimeout(loadingTimer)
      loadingState.active = true
      loadingState.error = false
    },
    finish() {
      loadingState.active = false
    },
    error() {
      loadingState.active = false
      loadingState.error = true
      clearTimeout(loadingTimer)
      loadingTimer = setTimeout(() => {
        loadingState.error = false
      }, 1500)
    },
  }
}
