<script setup>
import { getUserInfo, getOpenVPNClientList, kickOpenVPNClient } from '@/api/index.js'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { useOpenVPNClientStore, useUserStore } from '@/stores/index.js'
import { onMounted, onUnmounted } from 'vue'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()

const user = useUserStore()
const openVPNClient = useOpenVPNClientStore()

const headers = [
  {
    title: 'ID',
    key: 'id',
    width: 50,
    sortable: false,
  },
  {
    title: '用户名',
    key: 'username',
    width: 100,
    sortable: false,
  },
  {
    title: 'IP地址',
    key: 'ip_addr',
    width: 150,
    sortable: false,
  },
  {
    title: '认证时间',
    key: 'auth_time',
    width: 200,
    sortable: false,
  },
  {
    title: '操作',
    key: 'action',
    width: 150,
    sortable: false,
  },
]

function formatTime(ts) {
  if (!ts) return '-'
  const date = new Date(ts * 1000)
  return date.toLocaleString()
}

const dialogError = (content) => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定',
  })
  loadingBar.error()
}
function kickClient(row) {
  dialog.info({
    title: '是否踢出该客户端',
    content: `是否确认踢出客户端 ${row.username}(${row.ip_addr})？`,
    negativeText: '取消',
    positiveText: '确定',
    async onPositiveClick() {
      let [status, data] = await kickOpenVPNClient(row.id)
      if (!status) {
        dialog.error({
          title: '踢出失败',
          content: data,
          positiveText: '确定',
        })
      } else {
        message.success('踢出成功')
      }
      await loadDataList()
    }
  })
}
async function loadUserInfo() {
  let [status, data] = await getUserInfo()
  if (!status) {
    return dialogError(data)
  }
  user.setUserInfo(data)
  return true
}
async function loadOpenVPNClientList() {
  let [status, data] = await getOpenVPNClientList()
  if (!status) {
    return dialogError(data)
  }
  openVPNClient.clients = data.results.data
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!(await loadUserInfo())) return
  if (!(await loadOpenVPNClientList())) return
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
    <v-card-title class="page-title">OpenVPN 客户端管理</v-card-title>
    <v-card-text class="pt-4">
      <v-data-table
        :headers="headers"
        :items="openVPNClient.clients"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.auth_time="{ item }">
          {{ formatTime(item.auth_time) }}
        </template>
        <template #item.action="{ item }">
          <v-btn size="small" color="error" @click="kickClient(item)">踢出客户端</v-btn>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>
</template>
