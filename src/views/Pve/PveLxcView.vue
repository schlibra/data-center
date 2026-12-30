<script setup>

import {
  getUserInfo,
  listPveLxc,
  listPveNode,
  rebootPveLxcStatus, resumePveLxcStatus,
  shutdownPveLxcStatus, startPveLxcStatus,
  stopPveLxcStatus, suspendPveLxcStatus
} from '@/api/index.js'
import { onMounted, onUnmounted, computed } from 'vue'
import { event } from '@/utils/event.js'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { usePveLxcStore, usePveNodeStore, useUserStore } from '@/stores/index.js'
import { calcSize } from '@/utils/index.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()

const pveNodeSelectOptions = computed(() => pveNode.nodes.map(item => {
  return {
    title: item.node,
    value: item.node
  }
}))

const dialogError = content => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定'
  })
  loadingBar.error()
}

const user = useUserStore()
const pveNode = usePveNodeStore()
const pveLxc = usePveLxcStore()

const headers = [
  {
    title: '容器ID',
    key: 'vmid',
    width: 80,
    sortable: false,
  },
  {
    title: '容器名称',
    key: 'name',
    width: 100,
    sortable: false,
  },
  {
    title: '状态',
    key: 'status',
    width: 100,
    sortable: false,
  },
  {
    title: '内存',
    key: 'mem',
    width: 150,
    sortable: false,
  },
  {
    title: '硬盘',
    key: 'disk',
    width: 150,
    sortable: false,
  },
  {
    title: 'Swap',
    key: 'swap',
    width: 150,
    sortable: false,
  },
  {
    title: '操作',
    key: 'action',
    width: 300,
    sortable: false,
  }
]

function statusColor(status) {
  return status === 'running' ? 'success' : status === 'stopped' ? 'error' : 'warning'
}
function statusText(status) {
  return status === 'running' ? '运行' : status === 'stopped' ? '停止' : status
}

function actionLxc(row, actionText, actionFunction) {
  dialog.info({
    title: `${actionText}容器`,
    content: `确定要${actionText}容器吗？`,
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      let [status, data] = await actionFunction(row)
      if (!status) {
        dialog.error({
          title: `${actionText}容器失败`,
          content: data,
          positiveText: '确定'
        })
      } else {
        message.success(`${actionText}容器成功`)
      }
      await loadDataList()
    }
  })
}
async function loadPveLxcList() {
  let [status, data] = await listPveLxc(pveLxc.node)
  if (!status) {
    return dialogError(data)
  }
  pveLxc.lxc = data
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
async function loadPveNodeList() {
  let [status, data] = await listPveNode()
  if (!status) {
    return dialogError(data)
  }
  pveNode.nodes = data
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!await loadUserInfo()) return
  if (!await loadPveNodeList()) return
  if (pveLxc.node === '') {
    pveLxc.node = pveNode.nodes[0].node
  }
  if (!await loadPveLxcList()) return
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
    <v-card-title class="page-title">PVE LXC管理</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-select
          :items="pveNodeSelectOptions"
          v-model="pveLxc.node"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 200px"
          @update:model-value="loadDataList()"
        />
      </div>
      <v-data-table
        :headers="headers"
        :items="pveLxc.lxc"
        item-value="vmid"
        density="compact"
        hover
      >
        <template #item.status="{ item }">
          <v-chip size="small" rounded="pill" variant="tonal" :color="statusColor(item.status)">
            {{ statusText(item.status) }}
          </v-chip>
        </template>
        <template #item.mem="{ item }">
          {{ calcSize(item.mem) }} / {{ calcSize(item.maxmem) }}
        </template>
        <template #item.disk="{ item }">
          {{ calcSize(item.disk) }} / {{ calcSize(item.maxdisk) }}
        </template>
        <template #item.swap="{ item }">
          {{ calcSize(item.swap) }} / {{ calcSize(item.maxswap) }}
        </template>
        <template #item.action="{ item }">
          <div class="d-flex flex-wrap ga-2 py-1">
            <template v-if="item.status === 'running'">
              <v-btn size="small" color="error" @click="actionLxc(item, '关闭', shutdownPveLxcStatus)">关机</v-btn>
              <v-btn size="small" color="error" @click="actionLxc(item, '停止', stopPveLxcStatus)">停止</v-btn>
              <v-btn size="small" color="warning" @click="actionLxc(item, '重启', rebootPveLxcStatus)">重启</v-btn>
              <v-btn size="small" color="info" @click="actionLxc(item, '暂停', suspendPveLxcStatus)">暂停</v-btn>
            </template>
            <template v-if="item.status === 'stopped'">
              <v-btn size="small" color="success" @click="actionLxc(item, '启动', startPveLxcStatus)">开机</v-btn>
              <v-btn size="small" color="info" @click="actionLxc(item, '恢复', resumePveLxcStatus)">恢复</v-btn>
            </template>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>
</template>
