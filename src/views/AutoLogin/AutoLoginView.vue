<script setup>
import {onMounted, onUnmounted, ref} from "vue";
import {getAutoLoginLink, getAutoLoginList, getUserInfo} from "@/api/index.js";
import {useDialog, useLoadingBar, useMessage} from "naive-ui";
import {useAutoLoginStore, useUserStore} from "@/stores/index.js";
import {event} from "@/utils/event.js";

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()

const user = useUserStore()
const autoLogins = useAutoLoginStore()
const scriptLatest = "1.0.2"
const scriptMeta = ref("")

const dialogError = content => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定'
  })
  loadingBar.error()
}

async function loadUserInfo() {
  let [status, data] = await getUserInfo()
  if (!status) {
    return dialogError(data)
  }
  user.setUserInfo(data)
  return true
}
async function loadAutoLoginList() {
  const [status, data] = await getAutoLoginList()
  if (!status) {
    return dialogError(data)
  }
  autoLogins.autoLogins = data
  return true
}

async function loadDataList() {
  loadingBar.start()
  if (!await loadUserInfo()) return
  if (!await loadAutoLoginList()) return
  loadingBar.finish()
}

async function openLogin(item) {
  const [status, data] = await getAutoLoginLink(item.id)
  if (!status) {
    dialog.error({
      title: '链接获取失败',
      content: data,
      positiveText: '确定'
    })
  } else {
    const targetWindow = window.open(data.url, '_blank')
    let timer = setInterval(() => {
      targetWindow.postMessage({autologin: data.data}, data.url)
    }, 100)
    window.addEventListener("message", e => {
      if (e.data.autoLoginReady) {
        clearInterval(timer)
      }
    })
  }
}
function checkSupport(site) {
  if (scriptMeta.value.status) {
    return scriptMeta.value.autoLoginSupportSites.indexOf(site) > -1
  } else {
    return false
  }
}
onMounted(async () => {
  await loadDataList()
  const timer = setInterval(()=> {
    const meta = document.querySelector('meta[name="sch-data-center-script"]')
    if (meta) {
      const data = JSON.parse(meta.content)
      if (data.status) {
        scriptMeta.value = data
        clearInterval(timer)
      }
    }
  }, 100)
  event.on('trigger-refresh', loadDataList)
})
onUnmounted(() => {
  event.off('trigger-refresh', loadDataList)
})
</script>

<template>
  <n-card size="large">
    <template #header>
      <n-h1 prefix="bar">快速登录</n-h1>
    </template>
    <n-space vertical>
      <template v-if="scriptMeta.status">
        <n-alert type="success" v-if="scriptMeta.version === scriptLatest">已安装快速登录辅助脚本 (v{{scriptMeta.version}})</n-alert>
        <n-alert type="warning" v-else>已安装快速登录辅助脚本v{{scriptMeta.version}}，最新版本v{{scriptLatest}}，<n-a href="/data-center-script.user.js">点击更新脚本</n-a></n-alert>
      </template>
      <n-alert type="error" v-else>没有安装快速登录辅助脚本，将无法使用快速登录功能，<n-a href="/data-center-script.user.js">点击安装脚本</n-a></n-alert>
      <n-space>
        <template v-for="item in autoLogins.autoLogins" :key="item.id">
          <n-space vertical align="center">
            <n-button :disabled="!checkSupport(item.site)" style="width: 64px !important;height: 64px!important;" @click="openLogin(item)">
              <n-avatar :src="item.icon" style="width: 40px!important;height: 40px!important;"></n-avatar>
            </n-button>
            <n-text :style="checkSupport(item.site) ? '':'color: gray'">{{item.name}}</n-text>
            <n-text type="error" style="font-size: 12px!important;" v-if="!scriptMeta.status">未安装脚本</n-text>
            <n-text type="warning" style="font-size: 12px!important;" v-else-if="!checkSupport(item.site)">脚本不支持该站点</n-text>
          </n-space>
        </template>
      </n-space>
    </n-space>
  </n-card>
</template>

<style scoped>

</style>