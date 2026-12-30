<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import { getAutoLoginLink, getAutoLoginList, getUserInfo } from '@/api/index.js'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { useAutoLoginStore, useUserStore } from '@/stores/index.js'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()

const user = useUserStore()
const autoLogins = useAutoLoginStore()
const scriptLatest = '1.0.2'
const scriptMeta = ref('')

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
      targetWindow.postMessage({ autologin: data.data }, data.url)
    }, 100)
    window.addEventListener('message', e => {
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
  const timer = setInterval(() => {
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
  <v-card rounded="lg" elevation="2">
    <v-card-title class="page-title">快速登录</v-card-title>
    <v-card-text class="pt-4">
      <div class="d-flex flex-column ga-4">
        <template v-if="scriptMeta.status">
          <v-alert
            type="success"
            variant="tonal"
            v-if="scriptMeta.version === scriptLatest"
          >
            已安装快速登录辅助脚本 (v{{ scriptMeta.version }})
          </v-alert>
          <v-alert type="warning" variant="tonal" v-else>
            已安装快速登录辅助脚本v{{ scriptMeta.version }}，最新版本v{{ scriptLatest }}，<a href="/data-center-script.user.js" class="alert-link">点击更新脚本</a>
          </v-alert>
        </template>
        <v-alert type="error" variant="tonal" v-else>
          没有安装快速登录辅助脚本，将无法使用快速登录功能，<a href="/data-center-script.user.js" class="alert-link">点击安装脚本</a>
        </v-alert>

        <div class="d-flex flex-wrap ga-5">
          <div
            v-for="item in autoLogins.autoLogins"
            :key="item.id"
            class="autologin-item d-flex flex-column align-center ga-1"
          >
            <v-btn
              class="autologin-btn"
              variant="tonal"
              color="primary"
              :disabled="!checkSupport(item.site)"
              @click="openLogin(item)"
            >
              <img :src="item.icon" alt="" class="autologin-icon" />
            </v-btn>
            <span :class="checkSupport(item.site) ? '' : 'muted'">{{ item.name }}</span>
            <span v-if="!scriptMeta.status" class="autologin-tip error-tip">未安装脚本</span>
            <span v-else-if="!checkSupport(item.site)" class="autologin-tip warning-tip">脚本不支持该站点</span>
          </div>
        </div>
      </div>
    </v-card-text>
  </v-card>
</template>

<style scoped>
.autologin-item {
  width: 96px;
}

.autologin-btn {
  width: 64px;
  height: 64px;
  min-width: 64px !important;
  padding: 0;
}

.autologin-icon {
  width: 40px;
  height: 40px;
  border-radius: 6px;
  object-fit: contain;
}

.muted {
  opacity: 0.55;
}

.autologin-tip {
  font-size: 12px;
  line-height: 1.2;
  text-align: center;
}

.error-tip {
  color: rgb(var(--v-theme-error));
}

.warning-tip {
  color: rgb(var(--v-theme-warning));
}

.alert-link {
  color: inherit;
  text-decoration: underline;
}
</style>
