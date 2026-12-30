<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { calcSize } from '@/utils'
import { clearOfflineProxyFrpAdmin, getFrpAdminProxyList, getUserInfo } from '@/api'
import { useFrpProxyStore, useUserStore } from '@/stores'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()
const user = useUserStore()
const frpProxy = useFrpProxyStore()

const phaseFilter = ref('')
const tokenFilter = ref('')
const typeFilter = ref('')

const phaseOptions = [
  { title: '全部', value: '' },
  { title: '在线', value: 'online' },
  { title: '离线', value: 'offline' },
]

const tokenOptions = computed(() => {
  const list = {}
  frpProxy.proxy.forEach((item) => {
    list[item.user] = item.user
  })
  return [
    { title: '全部', value: '' },
    ...Object.keys(list).map((key) => ({ title: key, value: key })),
  ]
})

const typeOptions = computed(() => {
  const list = {}
  frpProxy.proxy.forEach((item) => {
    if (item.spec?.type) list[item.spec.type] = item.spec.type
  })
  return [
    { title: '全部', value: '' },
    ...Object.keys(list).map((key) => ({ title: key, value: key })),
  ]
})

const filteredProxy = computed(() =>
  frpProxy.proxy.filter((row) => {
    if (phaseFilter.value !== '' && row.status?.phase !== phaseFilter.value) return false
    if (tokenFilter.value !== '' && row.user !== tokenFilter.value) return false
    if (typeFilter.value !== '' && row.spec?.type !== typeFilter.value) return false
    return true
  })
)

const headers = [
  {
    title: '状态',
    key: 'status.phase',
    width: 100,
    sortable: false,
  },
  {
    title: '名称',
    key: 'name',
    width: 200,
    sortable: false,
  },
  {
    title: '远程端口',
    key: 'remotePort',
    width: 100,
    sort: (rowA, rowB) => {
      const portA = rowA.spec?.[rowA.spec?.type]?.remotePort ?? 0
      const portB = rowB.spec?.[rowB.spec?.type]?.remotePort ?? 0
      return portA - portB
    },
  },
  {
    title: 'Token',
    key: 'user',
    width: 100,
    sortable: false,
  },
  {
    title: '类型',
    key: 'spec.type',
    width: 80,
    sortable: false,
  },
  {
    title: '今日入站流量',
    key: 'status.todayTrafficIn',
    width: 130,
    sort: (rowA, rowB) => (rowA.status?.todayTrafficIn ?? 0) - (rowB.status?.todayTrafficIn ?? 0),
  },
  {
    title: '今日出站流量',
    key: 'status.todayTrafficOut',
    width: 130,
    sort: (rowA, rowB) => (rowA.status?.todayTrafficOut ?? 0) - (rowB.status?.todayTrafficOut ?? 0),
  },
  {
    title: '当前连接数量',
    key: 'status.curConns',
    width: 110,
    sortable: false,
  },
  {
    title: '上次连接时间',
    key: 'status.lastStartAt',
    width: 200,
    sortable: false,
  },
  {
    title: '上次断开时间',
    key: 'status.lastCloseAt',
    width: 200,
    sortable: false,
  },
]

function statusColor(phase) {
  return phase === 'online' ? 'success' : phase === 'offline' ? 'grey' : 'warning'
}
function statusText(phase) {
  return phase === 'online' ? '在线' : phase === 'offline' ? '离线' : '未知'
}
function typeColor(type) {
  return type === 'tcp' ? 'success' : type === 'udp' ? 'info' : 'grey'
}
function displayName(row) {
  return row.name.replace(`${row.user}.`, '')
}
function remotePort(row) {
  const type = row.spec?.type
  return row.spec?.[type]?.remotePort
}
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
function clearOffline() {
  dialog.info({
    title: '清理离线映射',
    content: '确定要清理离线映射吗？',
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      let [status, data] = await clearOfflineProxyFrpAdmin()
      if (!status) {
        dialog.error({
          title: '清理失败',
          content: data,
          positiveText: '确定',
        })
      } else {
        message.success('清理成功')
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
async function loadFrpProxyList() {
  let [status, data] = await getFrpAdminProxyList()
  if (!status) {
    return dialogError(data)
  }
  frpProxy.proxy = data
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!(await loadUserInfo())) return
  if (!await loadFrpProxyList()) return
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
    <v-card-title class="page-title">Frp 映射管理（管理员）</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn size="large" color="warning" @click="clearOffline">清理离线</v-btn>
        <v-spacer />
        <v-select
          v-model="phaseFilter"
          :items="phaseOptions"
          label="状态"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 150px"
        />
        <v-select
          v-model="tokenFilter"
          :items="tokenOptions"
          label="Token"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 190px"
        />
        <v-select
          v-model="typeFilter"
          :items="typeOptions"
          label="类型"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 130px"
        />
      </div>
      <v-data-table
        :headers="headers"
        :items="filteredProxy"
        item-value="name"
        density="compact"
        hover
      >
        <template #item.status.phase="{ item }">
          <v-chip
            size="small"
            rounded="pill"
            variant="tonal"
            :color="statusColor(item.status?.phase)"
          >
            {{ statusText(item.status?.phase) }}
          </v-chip>
        </template>
        <template #item.name="{ item }">
          {{ displayName(item) }}
        </template>
        <template #item.remotePort="{ item }">
          {{ remotePort(item) }}
        </template>
        <template #item.spec.type="{ item }">
          <v-chip size="small" rounded="pill" variant="tonal" :color="typeColor(item.spec?.type)">
            {{ item.spec?.type }}
          </v-chip>
        </template>
        <template #item.status.todayTrafficIn="{ item }">
          {{ calcSize(item.status?.todayTrafficIn) }}
        </template>
        <template #item.status.todayTrafficOut="{ item }">
          {{ calcSize(item.status?.todayTrafficOut) }}
        </template>
        <template #item.status.lastStartAt="{ item }">
          {{ formatTime(item.status?.lastStartAt) }}
        </template>
        <template #item.status.lastCloseAt="{ item }">
          {{ formatTime(item.status?.lastCloseAt) }}
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>
</template>
