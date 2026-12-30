<script setup>
import { onMounted, onUnmounted } from 'vue'
import { useDialog, useLoadingBar } from '@/utils/feedback.js'
import { getFrpAdminClientList, getFrpClientList, getUserInfo } from '@/api'
import { useFrpClientStore, useUserStore } from '@/stores'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const loadingBar = useLoadingBar()
const user = useUserStore()
const frpClient = useFrpClientStore()

const headers = [
  {
    title: '状态',
    key: 'online',
    width: 70,
  },
  {
    title: 'Token',
    key: 'user',
    width: 100,
  },
  {
    title: '客户端IP',
    key: 'clientIP',
    width: 150,
  },
  {
    title: '主机名',
    key: 'hostname',
    width: 150,
  },
  {
    title: '客户端ID',
    key: 'clientID',
    width: 160,
  },
  {
    title: '客户端版本',
    key: 'version',
    width: 100,
  },
  {
    title: '首次连接时间',
    key: 'firstConnectedAt',
    width: 200,
  },
  {
    title: '上次连接时间',
    key: 'lastConnectedAt',
    width: 200,
  },
]

function formatTime(ts) {
  if (!ts) return '-'
  const time = new Date()
  time.setTime(ts * 1000)
  return time.toLocaleString()
}

const dialogError = (content) => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定',
  })
  loadingBar.error()
}
async function loadFrpClientList() {
  let [status, data] = await getFrpAdminClientList()
  if (!status) {
    return dialogError(data)
  }
  frpClient.client = data
  return true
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
  if (!await loadFrpClientList()) return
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
    <v-card-title class="page-title">Frp 客户端管理（管理员）</v-card-title>
    <v-card-text class="pt-4">
      <v-data-table
        :headers="headers"
        :items="frpClient.client"
        item-value="clientID"
        density="compact"
        hover
      >
        <template #item.online="{ item }">
          <v-chip
            size="small"
            rounded="pill"
            variant="tonal"
            :color="item.online ? 'success' : 'grey'"
          >
            {{ item.online ? '在线' : '离线' }}
          </v-chip>
        </template>
        <template #item.firstConnectedAt="{ item }">
          {{ formatTime(item.firstConnectedAt) }}
        </template>
        <template #item.lastConnectedAt="{ item }">
          {{ formatTime(item.lastConnectedAt) }}
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>
</template>
