<script setup>
import { onMounted, onUnmounted } from 'vue'
import { getUserInfo, listPveNode } from '@/api/index.js'
import { usePveLxcStore, usePveNodeStore, usePveQemuStore, useUserStore } from '@/stores/index.js'
import { useDialog, useLoadingBar } from '@/utils/feedback.js'
import { calcSize, calcTime } from '@/utils/index.js'
import { event } from '@/utils/event.js'
import router from '@/router/index.js'

const dialog = useDialog()
const loadingBar = useLoadingBar()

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
const pveQemu = usePveQemuStore()
const pveLxc = usePveLxcStore()

const headers = [
  {
    title: '节点ID',
    key: 'node',
    width: 100,
    sortable: false,
  },
  {
    title: '节点状态',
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
    title: '运行时长',
    key: 'uptime',
    width: 150,
    sortable: false,
  },
  {
    title: '操作',
    key: 'action',
    width: 250,
    sortable: false,
  }
]
function goQemu(row) {
  pveQemu.node = row.node
  router.push('/pve/qemu')
}
function goLxc(row) {
  pveLxc.node = row.node
  router.push('/pve/lxc')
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
    <v-card-title class="page-title">PVE 节点管理</v-card-title>
    <v-card-text class="pt-4">
      <v-data-table
        :headers="headers"
        :items="pveNode.nodes"
        item-value="node"
        density="compact"
        hover
      >
        <template #item.status="{ item }">
          <v-chip
            size="small"
            rounded="pill"
            variant="tonal"
            :color="item.status === 'online' ? 'success' : 'grey'"
          >
            {{ item.status === 'online' ? '在线' : '离线' }}
          </v-chip>
        </template>
        <template #item.mem="{ item }">
          {{ calcSize(item.mem) }} / {{ calcSize(item.maxmem) }}
        </template>
        <template #item.disk="{ item }">
          {{ calcSize(item.disk) }} / {{ calcSize(item.maxdisk) }}
        </template>
        <template #item.uptime="{ item }">
          {{ calcTime(item.uptime) }}
        </template>
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="info" @click="goQemu(item)">QEMU管理</v-btn>
            <v-btn size="small" color="primary" @click="goLxc(item)">LXC管理</v-btn>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>
</template>
