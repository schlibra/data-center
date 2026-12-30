<script setup>
import {
  getUserInfo,
  listPveNode,
  listPveQemu, rebootPveQemuStatus, resetPveQemuStatus, resumePveQemuStatus, shutdownPveQemuStatus,
  startPveQemuStatus,
  stopPveQemuStatus,
  suspendPveQemuStatus
} from '@/api/index.js'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { usePveNodeStore, usePveQemuStore, useUserStore } from '@/stores/index.js'
import { onMounted, onUnmounted, computed, ref } from 'vue'
import { event } from '@/utils/event.js'
import { calcSize } from '@/utils/index.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()

const user = useUserStore()
const pveNode = usePveNodeStore()
const pveQemu = usePveQemuStore()

const checkedRows = ref([])

const pveNodeSelectOptions = computed(() => pveNode.nodes.map(item => {
  return {
    title: item.node,
    value: item.node,
  }
}))

const headers = [
  {
    title: '状态',
    key: 'status',
    width: 80,
    sortable: false,
  },
  {
    title: '虚拟机ID',
    key: 'vmid',
    width: 100,
    sort: (rowA, rowB) => rowA.vmid - rowB.vmid,
  },
  {
    title: '虚拟机名称',
    key: 'name',
    width: 100,
    sortable: false,
  },
  {
    title: '标签',
    key: 'tags',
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
    width: 100,
    sortable: false,
  },
  {
    title: '操作',
    key: 'action',
    width: 400,
    sortable: false,
  }
]

function statusColor(status) {
  return status === 'running' ? 'success' : status === 'stopped' ? 'error' : 'warning'
}
function statusText(status) {
  return status === 'running' ? '正常' : status === 'stopped' ? '停止' : status
}
function diskText(row) {
  return row.disk ? `${calcSize(row.disk)} / ${calcSize(row.maxdisk)}` : calcSize(row.maxdisk)
}

const dialogError = content => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定',
  })
  loadingBar.error()
}
function actionQemu(row, actionText, actionFunction) {
  dialog.info({
    title: `${actionText}虚拟机`,
    content: `确定要${actionText}虚拟机${row.name}吗？`,
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      let [status, data] = await actionFunction(pveQemu.node, row.vmid)
      if (!status) {
        return dialog.error({
          title: `${actionText}失败`,
          content: data,
          positiveText: '确定',
        })
      } else {
        message.success(`${actionText}成功`)
      }
      await loadDataList()
    }
  })
}
function multiActionQemu(actionText, actionFunction) {
  if (checkedRows.value.length === 0) {
    message.warning('请选择要批量操作的虚拟机')
  } else {
    dialog.info({
      title: `批量${actionText}虚拟机`,
      content: `确定要批量${actionText}虚拟机吗？`,
      positiveText: '确定',
      negativeText: '取消',
      async onPositiveClick() {
        let successCount = 0
        let failCount = 0
        let error_msg = []
        for (const item of checkedRows.value) {
          let [status, data] = await actionFunction(pveQemu.node, item)
          if (!status) {
            failCount++
            error_msg.push(data)
          } else {
            successCount++
          }
        }
        dialog.info({
          title: `批量${actionText}完成`,
          content: `批量${actionText}完成，成功${successCount}个，失败${failCount}个` + (failCount ? `，失败原因：${error_msg.join(';')}` : '' + ``),
          positiveText: '确定'
        })
        await loadDataList()
      }
    })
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
async function loadPveQemuList() {
  let [status, data] = await listPveQemu(pveQemu.node)
  if (!status) {
    return dialogError(data)
  }
  pveQemu.qemu = data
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
  if (pveQemu.node === '') {
    pveQemu.node = pveNode.nodes[0].node
  }
  if (!await loadPveQemuList()) return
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
    <v-card-title class="page-title">PVE QEMU管理</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-select
          :items="pveNodeSelectOptions"
          v-model="pveQemu.node"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 200px"
          @update:model-value="loadDataList()"
        />
        <v-btn size="small" color="success" @click="multiActionQemu('启动', startPveQemuStatus)">批量开机</v-btn>
        <v-btn size="small" color="error" @click="multiActionQemu('关闭', shutdownPveQemuStatus)">批量关机</v-btn>
        <v-btn size="small" color="error" @click="multiActionQemu('停止', stopPveQemuStatus)">批量停止</v-btn>
        <v-btn size="small" color="warning" @click="multiActionQemu('重启', rebootPveQemuStatus)">批量重启</v-btn>
        <v-btn size="small" color="warning" @click="multiActionQemu('重置', resetPveQemuStatus)">批量重置</v-btn>
        <v-btn size="small" color="info" @click="multiActionQemu('暂停', suspendPveQemuStatus)">批量暂停</v-btn>
        <v-btn size="small" color="info" @click="multiActionQemu('恢复', resumePveQemuStatus)">批量恢复</v-btn>
      </div>
      <v-data-table
        :headers="headers"
        :items="pveQemu.qemu"
        item-value="vmid"
        v-model="checkedRows"
        show-select
        density="compact"
        hover
      >
        <template #item.status="{ item }">
          <v-chip size="small" rounded="pill" variant="tonal" :color="statusColor(item.status)">
            {{ statusText(item.status) }}
          </v-chip>
        </template>
        <template #item.tags="{ item }">
          <div v-if="!item.tags">-</div>
          <div v-else class="d-flex flex-wrap ga-1 py-1">
            <v-chip
              v-for="tag in item.tags.split(';')"
              :key="tag"
              size="x-small"
              rounded="pill"
              variant="tonal"
              :color="tag.indexOf('172.16.') > -1 ? 'success' : 'info'"
            >
              {{ tag }}
            </v-chip>
          </div>
        </template>
        <template #item.mem="{ item }">
          {{ calcSize(item.mem) }} / {{ calcSize(item.maxmem) }}
        </template>
        <template #item.disk="{ item }">
          {{ diskText(item) }}
        </template>
        <template #item.action="{ item }">
          <div class="d-flex flex-wrap ga-2 py-1">
            <template v-if="item.status === 'stopped'">
              <v-btn size="small" color="success" @click="actionQemu(item, '启动', startPveQemuStatus)">开机</v-btn>
              <v-btn size="small" color="info" @click="actionQemu(item, '恢复', resumePveQemuStatus)">恢复</v-btn>
            </template>
            <template v-if="item.status === 'running'">
              <v-btn size="small" color="error" @click="actionQemu(item, '关闭', shutdownPveQemuStatus)">关机</v-btn>
              <v-btn size="small" color="warning" @click="actionQemu(item, '重启', rebootPveQemuStatus)">重启</v-btn>
              <v-btn size="small" color="warning" @click="actionQemu(item, '重置', resetPveQemuStatus)">重置</v-btn>
              <v-btn size="small" color="error" @click="actionQemu(item, '停止', stopPveQemuStatus)">停止</v-btn>
              <v-btn size="small" color="warning" @click="actionQemu(item, '暂停', suspendPveQemuStatus)">暂停</v-btn>
            </template>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>
</template>
