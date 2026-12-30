<script setup>
import { onMounted, onUnmounted } from 'vue'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import {
  useAdminGroupStore,
  useAdminPermissionStore,
  useAdminUserStore, useConfigStore,
  useFrpAdminClientStore,
  useFrpAdminProxyStore,
  useFrpAdminRuleStore,
  useFrpAdminTokenStore,
  useFrpClientStore,
  useFrpProxyStore,
  useFrpRuleStore,
  useFrpTokenStore,
  useTokenStore,
  useUserStore,
} from '@/stores'
import {
  getAdminGroupList,
  getAdminPermissionList,
  getAdminUserList,
  getFrpAdminClientList,
  getFrpAdminProxyList,
  getFrpAdminRuleList,
  getFrpAdminTokenList,
  getFrpClientList,
  getFrpProxyList,
  getFrpRuleList,
  getFrpTokenList,
  getUserInfo,
} from '@/api'
import router from '@/router/index.js'
import { getConfig } from '@/api/config.js'
import { event } from '@/utils/event.js'
import CountUp from '@/components/count-up.vue'

const loadingBar = useLoadingBar()
const dialog = useDialog()
const message = useMessage()
const config = useConfigStore()
const user = useUserStore()
const token = useTokenStore()
const frpToken = useFrpTokenStore()
const frpRule = useFrpRuleStore()
const frpClient = useFrpClientStore()
const frpProxy = useFrpProxyStore()
const adminUser = useAdminUserStore()
const adminGroup = useAdminGroupStore()
const adminPermission = useAdminPermissionStore()
const frpAdminToken = useFrpAdminTokenStore()
const frpAdminRule = useFrpAdminRuleStore()
const frpAdminClient = useFrpAdminClientStore()
const frpAdminProxy = useFrpAdminProxyStore()

const dialogError = (msg) => {
  dialog.error({
    title: '数据获取失败',
    content: msg,
    positiveText: '确定',
  })
  loadingBar.error()
}
function goUser() {
  router.push('/user')
}
async function loadUserInfo() {
  let [status, data] = await getUserInfo()
  if (!status) {
    return dialogError(data)
  }
  user.setUserInfo(data)
  return true
}
async function loadFrpTokenList() {
  let [status, data] = await getFrpTokenList()
  if (!status) {
    return dialogError(data)
  }
  frpToken.tokens = data
  return true
}
async function loadFrpRuleList() {
  let [status, data] = await getFrpRuleList()
  if (!status) {
    return dialogError(data)
  }
  frpRule.rules = data
  return true
}
async function loadFrpClientList() {
  let [status, data] = await getFrpClientList()
  if (!status) {
    return dialogError(data)
  }
  frpClient.client = data
  return true
}
async function loadFrpProxyList() {
  let [status, data] = await getFrpProxyList()
  if (!status) {
    return dialogError(data)
  }
  frpProxy.proxy = data
  return true
}
async function loadAdminUserList() {
  let [status, data] = await getAdminUserList()
  if (!status) {
    return dialogError(data)
  }
  adminUser.users = data
  return true
}
async function loadAdminGroupList() {
  let [status, data] = await getAdminGroupList()
  if (!status) {
    return dialogError(data)
  }
  adminGroup.groups = data
  return true
}
async function loadAdminPermissionList() {
  let [status, data] = await getAdminPermissionList()
  if (!status) {
    return dialogError(data)
  }
  adminPermission.permissions = data
  return true
}
async function loadFrpAdminTokenList() {
  let [status, data] = await getFrpAdminTokenList()
  if (!status) {
    return dialogError(data)
  }
  frpAdminToken.tokens = data
  return true
}
async function loadFrpAdminRuleList() {
  let [status, data] = await getFrpAdminRuleList()
  if (!status) {
    return dialogError(data)
  }
  frpAdminRule.rules = data
  return true
}
async function loadFrpAdminClientList() {
  let [status, data] = await getFrpAdminClientList()
  if (!status) {
    return dialogError(data)
  }
  frpAdminClient.client = data
  return true
}
async function loadFrpAdminProxyList() {
  let [status, data] = await getFrpAdminProxyList()
  if (!status) {
    return dialogError(data)
  }
  frpAdminProxy.proxy = data
  return true
}
async function loadConfig(key) {
  let [status, data] = await getConfig(key)
  if (!status) {
    return message.error(`加载配置失败：${data}`)
  } else {
    try {
      config.config[key] = parseInt(data)
    } catch (e) {
      config.config[key] = data
    }
    return true
  }
}
async function loadBasicData() {
  if (!(await loadUserInfo())) return
  await loadConfig('frp.enable')
  await loadConfig('openvpn.enable')
  await loadConfig('mail.enable')
  await loadConfig('outlook.enable')
  await loadConfig('proxmox.enable')
  await loadConfig('autologin.enable')
  if (!!config.config['frp.enable']) {
    if (user.hasPermission('frp.token.get')) {
      if (!(await loadFrpTokenList())) return
    }
    if (user.hasPermission('frp.rule.get')) {
      if (!(await loadFrpRuleList())) return
    }
    if (user.hasPermission('frp.api.client')) {
      if (!(await loadFrpClientList())) return
    }
    if (user.hasPermission('frp.api.proxy')) {
      if (!(await loadFrpProxyList())) return
    }
  }
  return true
}
async function loadAdminData() {
  if (!(await loadAdminUserList())) return
  if (!(await loadAdminGroupList())) return
  if (!(await loadAdminPermissionList())) return
  if (!(await loadFrpAdminTokenList())) return
  if (!(await loadFrpAdminRuleList())) return
  if (!(await loadFrpAdminClientList())) return
  if (!(await loadFrpAdminProxyList())) return
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!token.token) {
    router.push('/login')
    loadingBar.error()
    return
  }
  if (!(await loadBasicData())) return
  if (user.isAdmin) if (!(await loadAdminData())) return
  loadingBar.finish()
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
    <v-card-title class="page-title">首页</v-card-title>
    <v-card-text class="pt-4">
      <v-timeline density="compact" side="end" align="start" truncate-line="both">
        <v-timeline-item dot-color="info" size="small">
          <div class="timeline-title">用户信息</div>
          <v-card variant="tonal" rounded="lg">
            <v-table density="compact">
              <thead>
                <tr>
                  <th>用户ID</th>
                  <th>用户名</th>
                  <th>昵称</th>
                  <th>用户组名称</th>
                  <th>用户组ID</th>
                  <th>用户中心</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td>{{ user.userId }}</td>
                  <td>{{ user.username }}</td>
                  <td>{{ user.nickname }}</td>
                  <td>{{ user.groupName }}</td>
                  <td>{{ user.groupId }}</td>
                  <td>
                    <v-btn @click="goUser()" size="small" color="primary">用户中心</v-btn>
                  </td>
                </tr>
              </tbody>
            </v-table>
          </v-card>
        </v-timeline-item>

        <v-timeline-item
          dot-color="success"
          size="small"
          v-if="user.hasPermission('menu.frp') && !!config.config['frp.enable']"
        >
          <div class="timeline-title">Frp信息</div>
          <v-card variant="tonal" rounded="lg">
            <v-table density="compact">
              <thead>
                <tr>
                  <th>Token数量</th>
                  <th>端口规则数量</th>
                  <th>客户端数量</th>
                  <th>映射数量</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td><CountUp :to="frpToken.count" /></td>
                  <td><CountUp :to="frpRule.count" /></td>
                  <td><CountUp :to="frpClient.count" /></td>
                  <td><CountUp :to="frpProxy.count" /></td>
                </tr>
              </tbody>
            </v-table>
          </v-card>
        </v-timeline-item>

        <v-timeline-item
          dot-color="success"
          size="small"
          v-if="user.isAdmin && !!config.config['frp.enable']"
        >
          <div class="timeline-title">Frp信息（管理员）</div>
          <v-card variant="tonal" rounded="lg">
            <v-table density="compact">
              <thead>
                <tr>
                  <th>Token数量</th>
                  <th>端口规则数量</th>
                  <th>客户端数量</th>
                  <th>映射数量</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td><CountUp :to="frpAdminToken.count" /></td>
                  <td><CountUp :to="frpAdminRule.count" /></td>
                  <td><CountUp :to="frpAdminClient.count" /></td>
                  <td><CountUp :to="frpAdminProxy.count" /></td>
                </tr>
              </tbody>
            </v-table>
          </v-card>
        </v-timeline-item>

        <v-timeline-item dot-color="success" size="small" v-if="user.isAdmin">
          <div class="timeline-title">管理员信息</div>
          <v-card variant="tonal" rounded="lg">
            <v-table density="compact">
              <thead>
                <tr>
                  <th>用户数量</th>
                  <th>用户组数量</th>
                  <th>用户权限数量</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td><CountUp :to="adminUser.count" /></td>
                  <td><CountUp :to="adminGroup.count" /></td>
                  <td><CountUp :to="adminPermission.count" /></td>
                </tr>
              </tbody>
            </v-table>
          </v-card>
        </v-timeline-item>
      </v-timeline>
    </v-card-text>
  </v-card>
</template>

<style scoped>
.timeline-title {
  font-size: 0.95rem;
  font-weight: 600;
  margin-bottom: 8px;
}
</style>
