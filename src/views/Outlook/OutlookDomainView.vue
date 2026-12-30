<script setup>

import { onMounted, onUnmounted, ref } from 'vue'
import { event } from '@/utils/event.js'
import { createOutlookDomain, deleteOutlookDomain, getUserInfo, listOutlookDomain, updateOutlookDomain } from '@/api/index.js'
import { useOutlookDomainStore, useOutlookListStore, useUserStore } from '@/stores/index.js'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import router from '@/router/index.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()

const headers = [
  {
    title: 'ID',
    key: 'id',
    width: 70,
    sort: (rowA, rowB) => rowA.id - rowB.id,
  },
  {
    title: '名称',
    key: 'name',
    width: 100,
    sortable: false,
  },
  {
    title: '数据表ID',
    key: 'table_id',
    width: 200,
    sortable: false,
  },
  {
    title: '操作',
    width: 250,
    key: 'action',
    sortable: false,
  }
]

const dialogError = content => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定'
  })
  loadingBar.error()
}

const user = useUserStore()
const outlookDomain = useOutlookDomainStore()
const outlookList = useOutlookListStore()

const showModal = ref(false)
const createDomain = ref(true)
const domainId = ref('')
const domainName = ref('')
const domainTableId = ref('')

function openCreateModal() {
  domainId.value = ''
  domainName.value = ''
  domainTableId.value = ''
  showModal.value = true
  createDomain.value = true
}
function openUpdateModal(row) {
  domainId.value = row.id
  domainName.value = row.name
  domainTableId.value = row.table_id
  showModal.value = true
  createDomain.value = false
}
function deleteDomain(row) {
  dialog.info({
    title: '是否删除',
    content: `是否删除域名 ${row.domain}（${row.name}）？`,
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      const [status, data] = await deleteOutlookDomain(row.id)
      if (!status) {
        dialog.error({
          title: '删除失败',
          content: data,
          positiveText: '确定'
        })
      } else {
        message.success('删除成功')
      }
      await loadDataList()
    }
  })
}
async function submitModal() {
  showModal.value = false
  if (createDomain.value) {
    const [status, data] = await createOutlookDomain(domainName.value, domainTableId.value)
    if (!status) {
      dialog.error({
        title: '创建失败',
        content: data,
        positiveText: '确定'
      })
    } else {
      message.success('创建成功')
    }
  } else {
    const [status, data] = await updateOutlookDomain(domainId.value, domainName.value, domainTableId.value)
    if (!status) {
      dialog.error({
        title: '更新失败',
        content: data,
        positiveText: '确定'
      })
    } else {
      message.success('更新成功')
    }
  }
  await loadDataList()
}
async function goOutlookList(row) {
  outlookList.domainId = row.id
  router.push('/outlook/list')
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
  return true
}

async function loadDataList() {
  loadingBar.start()
  if (!await loadUserInfo()) return
  if (!await loadOutlookDomainList()) return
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
    <v-card-title class="page-title">Outlook 分组管理</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn size="large" color="primary" @click="openCreateModal()">创建分组</v-btn>
      </div>
      <v-data-table
        :headers="headers"
        :items="outlookDomain.domain"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="primary" @click="openUpdateModal(item)">编辑</v-btn>
            <v-btn size="small" color="info" @click="goOutlookList(item)">邮箱列表</v-btn>
            <v-btn size="small" color="error" @click="deleteDomain(item)">删除</v-btn>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>

  <v-dialog v-model="showModal" max-width="440">
    <v-card rounded="lg">
      <v-card-title class="dialog-title">{{ createDomain ? '创建分组' : '编辑分组' }}</v-card-title>
      <v-card-text class="pt-4">
        <div class="d-flex flex-column ga-3">
          <v-text-field
            v-if="!createDomain"
            :model-value="domainId"
            label="ID"
            variant="outlined"
            density="comfortable"
            disabled
            readonly
          />
          <v-text-field
            v-model="domainName"
            label="名称"
            variant="outlined"
            density="comfortable"
          />
          <v-text-field
            v-model="domainTableId"
            label="数据表ID"
            variant="outlined"
            density="comfortable"
          />
        </div>
      </v-card-text>
      <v-card-actions class="pa-4 pt-0 justify-end ga-2">
        <v-btn size="large" variant="text" @click="showModal = false">取消</v-btn>
        <v-btn size="large" color="primary" variant="flat" @click="submitModal">确定</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<style scoped>
.dialog-title {
  font-size: 1.1rem;
  font-weight: 600;
  padding: 20px 24px 0;
}
</style>
