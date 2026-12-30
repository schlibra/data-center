import axios from 'axios'
import router from '@/router/index.js'
import { useTokenStore } from '@/stores'

// 请求时再读取 token，避免模块顶层调用 useTokenStore()（此时 Pinia 尚未安装）
axios.interceptors.request.use((config) => {
  const token = useTokenStore()
  config.headers.Authorization = `Bearer ${token.token}`
  return config
})

export function apiBack(res) {
  if (res.status === 200) {
    if (res.data.code === 200) {
      return [true, res.data.data]
    } else if (res.data.code === 401) {
      router.push('/login')
      return [false, res.data.message]
    } else if (res.data.code === 403) {
      if (location.pathname.startsWith("/admin")) {
        router.push('/')
      }
      return [false, res.data.message]
    } else {
      return [false, res.data.message]
    }
  } else {
    return [false, res.statusText]
  }
}
export function apiError(e) {
  return [false, `${e.name}: ${e.message}`]
}