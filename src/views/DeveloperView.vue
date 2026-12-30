<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { generateUserApiKey, getUserApiKey, getUserInfo } from '@/api'
import { useUserStore, useTokenStore } from '@/stores'
import router from '@/router'
import { event } from '@/utils/event.js'

const loadingBar = useLoadingBar()
const message = useMessage()
const dialog = useDialog()
const tokenRef = ref(null)
const apiKeyRef = ref(null)
const user = useUserStore()
const token = useTokenStore()

const dialogError = (content) => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定',
  })
  loadingBar.error()
}

const copyToken = () => {
  const el = tokenRef.value?.$el?.querySelector('textarea')
  if (!el) return
  el.select()
  document.execCommand('copy')
}
const copyApiKey = () => {
  const el = apiKeyRef.value?.$el?.querySelector('textarea')
  if (!el) return
  el.select()
  document.execCommand('copy')
}
function generateApiKey() {
  dialog.info({
    title: '是否生成API Key',
    content: '是否生成API Key，之前生成的API Key将失效',
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      let [status, data] = await generateUserApiKey()
      if (!status) {
        dialog.error({
          title: 'API Key生成失败',
          content: data,
          positiveText: '确定'
        })
      } else {
        message.success('API Key生成成功')
        token.apiKey = data.token
      }
    }
  })
}
async function getApiKey() {
  let [status, data] = await getUserApiKey()
  if (!status) {
    dialogError(data)
  } else {
    message.success('API Key获取成功')
    token.apiKey = data.token
  }
}
async function loadUserInfo() {
  let [status, data] = await getUserInfo()
  if (!status) {
    return dialogError(data)
  }
  user.setUserInfo(data)
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!(await loadUserInfo())) return
  loadingBar.finish()
}
function clearData() {
  dialog.info({
    title: '是否清空数据',
    content: '清空数据后将需要重新登录',
    positiveText: '确定',
    negativeText: '取消',
    positiveButtonProps: {
      type: 'error',
    },
    onPositiveClick() {
      localStorage.clear()
      message.success('数据清空成功')
      router.push('/login')
    },
  })
}
function clearCache() {
  caches.keys().then(
    keys => keys.forEach(item => {
      caches.delete(item)
    })
  )
  message.success('缓存清空成功')
  location.reload()
}
onMounted(async () => {
  await loadDataList()
  event.on('trigger-refresh', loadDataList)
})
onUnmounted(() => {
  event.off('trigger-refresh', loadDataList)
})
</script>

<template>
  <v-card rounded="lg" elevation="2">
    <v-card-title class="page-title">开发者功能</v-card-title>
    <v-card-text class="pt-5">
      <div class="d-flex flex-column ga-5">
        <div>
          <div class="form-label">用户Token</div>
          <div class="d-flex ga-3 align-center">
            <v-textarea
              ref="tokenRef"
              v-model="token.token"
              rows="5"
              placeholder="用户Token"
              variant="outlined"
              class="code-field"
              hide-details
            />
            <v-btn size="large" color="primary" @click="copyToken()">复制</v-btn>
          </div>
        </div>

        <div>
          <div class="form-label">API Key</div>
          <v-textarea
            ref="apiKeyRef"
            :model-value="token.apiKey"
            rows="5"
            placeholder="API Key"
            variant="outlined"
            class="code-field"
            hide-details
          />
          <div class="d-flex ga-3 mt-3">
            <v-btn color="warning" size="large" @click="generateApiKey()">生成Key</v-btn>
            <v-btn color="info" size="large" @click="getApiKey()">获取Key</v-btn>
            <v-btn color="primary" size="large" @click="copyApiKey()">复制</v-btn>
          </div>
        </div>

        <div>
          <div class="form-label">清空缓存</div>
          <div>用于在网站更新时清理缓存以同步最新版本页面</div>
          <v-btn class="mt-3" color="warning" size="large" @click="clearCache()">清空缓存</v-btn>
        </div>

        <div>
          <div class="form-label">清空数据</div>
          <div class="text-medium-emphasis">这个操作将会清空该站点在本地存储的所有数据，可能可以解决一些问题，清空后需要重新登录</div>
          <v-btn class="mt-3" color="error" size="large" @click="clearData()">清空数据</v-btn>
        </div>
      </div>
    </v-card-text>
  </v-card>
</template>

<style scoped>
.code-field {
  min-width: 600px;
  max-width: 900px;
}
</style>
