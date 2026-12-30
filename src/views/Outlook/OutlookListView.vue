<script setup>
import {
  getUserInfo,
  listOutlookDomain,
  listOutlookList,
} from '@/api/index.js'
import { computed, onMounted, onUnmounted } from 'vue'
import { event } from '@/utils/event.js'
import { useOutlookDomainStore, useOutlookListStore, useOutlookMessageStore, useUserStore } from '@/stores/index.js'
import { useDialog, useLoadingBar } from '@/utils/feedback.js'
import router from '@/router/index.js'

const dialog = useDialog()
const loadingBar = useLoadingBar()

const user = useUserStore()
const outlookDomain = useOutlookDomainStore()
const outlookList = useOutlookListStore()
const outlookMessage = useOutlookMessageStore()

const headers = [
  {
    title: 'ID',
    key: 'id',
    width: 100,
    sortable: false,
  },
  {
    title: '自增ID',
    width: 100,
    key: 'ID',
    sort: (rowA, rowB) => rowA.ID - rowB.ID,
  },
  {
    title: '邮箱',
    width: 100,
    key: 'email',
    sortable: false,
  },
  {
    title: '用户名',
    width: 120,
    key: 'username',
    sortable: false,
  },
  {
    title: '操作',
    key: 'action',
    width: 250,
    sortable: false,
  }
]

const dialogError = content => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定',
  })
  loadingBar.error()
}

const domainSelectOptions = computed(() => outlookDomain.domain.map(item => {
  return {
    title: item.name,
    value: item.id
  }
}))

function goOutlookMessage(row) {
  outlookMessage.mailRecord = row.id
  router.push('/outlook/message')
}
async function loadUserInfo() {
  const [status, data] = await getUserInfo()
  if (!status) {
    return dialogError(data)
  }
  user.setUserInfo(data)
  return true
}

async function loadOutlookDomainList() {
  const [status, data] = await listOutlookDomain()
  if (!status) {
    return dialogError(data)
  }
  outlookDomain.domain = data
  if (outlookDomain.count === 0) {
    return dialog.error({
      title: '没有创建邮箱域名',
      content: '请先创建邮箱域名',
      positiveText: '确定',
      onClose() {
        router.push('/outlook/domain')
      },
      onPositiveClick() {
        router.push('/outlook/domain')
      }
    })
  }
  return true
}
async function loadOutlookList() {
  if (outlookList.domainId === '') {
    outlookList.domainId = outlookDomain.domain[0].id
  }
  const [status, data] = await listOutlookList(outlookList.domainId)
  if (!status) {
    return dialogError(data)
  }
  outlookList.mail = data
  return true
}

async function loadDataList() {
  loadingBar.start()
  if (!await loadUserInfo()) return
  if (!await loadOutlookDomainList()) return
  if (!await loadOutlookList()) return
  loadingBar.finish()
}

onMounted(() => {
  loadDataList()
  event.on('trigger-refresh', loadDataList)
})
onUnmounted(() => {
  event.off('trigger-refresh', loadDataList)
})
</script>

<template>
  <v-card rounded="lg" elevation="2">
    <v-card-title class="page-title">Outlook 邮箱列表</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-select
          v-model="outlookList.domainId"
          :items="domainSelectOptions"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 300px"
          @click="loadDataList()"
          @update:model-value="loadDataList()"
        />
      </div>
      <v-data-table
        :headers="headers"
        :items="outlookList.mail"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="info" @click="goOutlookMessage(item)">邮件列表</v-btn>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>
</template>
