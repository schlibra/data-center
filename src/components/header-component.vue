<script setup>
import { computed, onMounted, ref } from 'vue'
import logo from '@/assets/logo.svg'

import {
  MoonOutline as DarkIcon,
  SunnyOutline as LightIcon,
  RefreshSharp as RefreshIcon,
} from '@vicons/ionicons5'
import { useThemeStore } from '@/stores/theme.js'
import { useMenuCollapseStore } from '@/stores/menu-collapse.js'
import { getConfig } from '@/api/config.js'
import { event } from '@/utils/event.js'
import { useDialog } from '@/utils/feedback.js'

const theme = useThemeStore()
const menuCollapse = useMenuCollapseStore()
const dialog = useDialog()
const siteName = ref('')

const noMenuList = ['/login', '/register', '/404']
const urlPath = ref(location.pathname)
const showMenu = computed(() => noMenuList.indexOf(urlPath.value) === -1)
const titleList = {
  '/': '首页',
  '/login': '登录',
  '/register': '注册',
  '/developer': '开发者功能',
  '/autologin': '快速登录',
  '/autologin/admin': '自动登录（管理员）',
  '/frp/token': 'Frp Token管理',
  '/frp/rule': 'Frp 端口规则管理',
  '/frp/client': 'Frp 客户端管理',
  '/frp/proxy': 'Frp 映射管理',
  '/frp/config': 'Frp 配置生成',
  '/frp/admin/token': 'Frp Token管理（管理员）',
  '/frp/admin/rule': 'Frp 端口规则管理（管理员）',
  '/frp/admin/client': 'Frp 客户端管理（管理员）',
  '/frp/admin/proxy': 'Frp 映射管理（管理员）',
  '/mail/domain': '邮箱 域名管理',
  '/mail/list': '邮箱 邮箱列表',
  '/mail/message': '邮箱 邮件管理',
  '/outlook/domain': 'Outlook 分组管理',
  '/outlook/list': 'Outlook 邮箱列表',
  '/outlook/message': 'Outlook 邮件管理',
  '/openvpn/user': 'OpenVPN 用户管理',
  '/openvpn/group': 'OpenVPN IP组管理',
  '/openvpn/client': 'OpenVPN 客户端管理',
  '/pve/node': 'PVE 节点管理',
  '/pve/qemu': 'PVE QEMU管理',
  '/pve/lxc': 'PVE LXC管理',
  '/admin/user': '管理员 用户管理',
  '/admin/group': '管理员 用户组管理',
  '/admin/permission': '管理员 权限管理',
  '/admin/system': '管理员 系统设置',
  '/admin/settings': '管理员 所有设置',
  '/admin/version': '管理员 版本管理',
  '/user': '用户中心',
}
const titleText = computed(() => titleList[urlPath.value])
const showRefresh = computed(() => urlPath.value !== '/login' && urlPath.value !== '/register' && urlPath.value !== '/404')
const refreshCount = ref(0)
setInterval(() => {
  urlPath.value = location.pathname
  document.title = titleText.value
}, 100)
const handleRefresh = () => {
  event.emit('trigger-refresh')
  event.emit('trigger-menu-refresh')
  loadDataList()
  refreshCount.value += 1
  setTimeout(() => {
    refreshCount.value = 0
  }, 1000)
  if (refreshCount.value === 5) {
    dialog.warning({
      title: '清空缓存',
      content: '是否清空页面缓存？',
      positiveText: '确定',
      negativeText: '取消',
      maskClosable: false,
      closable: false,
      closeOnEsc: false,
      onNegativeClick() {
        refreshCount.value = 0
      },
      onPositiveClick() {
        caches.keys().then(
          keys => keys.forEach(item => {
            caches.delete(item)
          })
        )
        dialog.success({
          title: '提示',
          content: '缓存清空成功',
          positiveText: '确定',
          maskClosable: false,
          onPositiveClick() {
            location.reload()
          }
        })
      }
    })
  }
}
async function loadSiteName() {
  if (showMenu) {
    let [status, data] = await getConfig('site.name')
    siteName.value = status && data ? data : 'Data-Center'
  }
}

async function loadDataList() {
  await loadSiteName()
}

onMounted(() => {
  loadDataList()
})
</script>

<template>
  <v-app-bar flat border="b" height="64" color="surface">
    <v-app-bar-nav-icon v-if="showMenu" @click="menuCollapse.collapse = !menuCollapse.collapse" />
    <img :src="logo" alt="logo" class="header-logo" :class="{ 'header-logo-first': !showMenu }" />
    <div class="header-titles">
      <h3 class="header-site-name">{{ siteName }}</h3>
      <span class="header-subtitle">{{ titleText }}</span>
    </div>
    <v-spacer />
    <v-btn v-if="showRefresh" icon variant="text" @click="handleRefresh">
      <v-icon><RefreshIcon /></v-icon>
    </v-btn>
    <v-btn icon variant="text" class="me-2" @click="theme.switchTheme()">
      <v-icon v-if="theme.dark"><LightIcon /></v-icon>
      <v-icon v-else><DarkIcon /></v-icon>
    </v-btn>
  </v-app-bar>
</template>

<style scoped>
.header-logo {
  width: 40px;
  height: 40px;
  margin-left: 4px;
  flex: none;
}

.header-logo-first {
  margin-left: 16px;
}

.header-titles {
  display: flex;
  align-items: baseline;
  gap: 12px;
  margin-left: 12px;
  min-width: 0;
  overflow: hidden;
}

.header-site-name {
  margin: 0;
  font-size: 1.25rem;
  font-weight: 600;
  white-space: nowrap;
}

.header-subtitle {
  font-size: 0.85rem;
  opacity: 0.65;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
