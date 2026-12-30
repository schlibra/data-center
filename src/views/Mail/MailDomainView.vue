<script setup>

import { onMounted, onUnmounted, ref } from 'vue'
import { event } from '@/utils/event.js'
import { createMailDomain, deleteMailDomain, getUserInfo, listMailDomain, updateMailDomain } from '@/api/index.js'
import { useMailDomainStore, useMailListStore, useUserStore } from '@/stores/index.js'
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
    title: '域名',
    key: 'domain',
    width: 100,
    sortable: false,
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
    title: '服务器',
    key: 'server',
    width: 200,
    sortable: false,
  },
  {
    title: '端口',
    key: 'port',
    width: 100,
    sortable: false,
  },
  {
    title: '启用SSL',
    width: 100,
    key: 'ssl',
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
const mailDomain = useMailDomainStore()
const mailList = useMailListStore()

const showModal = ref(false)
const createDomain = ref(true)
const domainId = ref('')
const domainValue = ref('')
const domainName = ref('')
const domainTableId = ref('')
const domainServer = ref('')
const domainPort = ref('')
const domainSSL = ref(false)

function openCreateModal() {
  domainId.value = ''
  domainValue.value = ''
  domainName.value = ''
  domainTableId.value = ''
  domainServer.value = ''
  domainPort.value = ''
  domainSSL.value = false
  showModal.value = true
  createDomain.value = true
}
function openUpdateModal(row) {
  domainId.value = row.id
  domainValue.value = row.domain
  domainName.value = row.name
  domainTableId.value = row.table_id
  domainServer.value = row.server
  domainPort.value = row.port
  domainSSL.value = row.ssl === '1' || row.ssl === 'Y'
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
      const [status, data] = await deleteMailDomain(row.id)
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
    const [status, data] = await createMailDomain(domainValue.value, domainName.value, domainTableId.value, domainServer.value, domainPort.value, domainSSL.value ? '1' : '0')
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
    const [status, data] = await updateMailDomain(domainId.value, domainValue.value, domainName.value, domainTableId.value, domainServer.value, domainPort.value, domainSSL.value ? '1' : '0')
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
async function updateSSL(row, value) {
  const [status, data] = await updateMailDomain(row.id, row.domain, row.name, row.table_id, row.server, row.port, value ? '1' : '0')
  if (!status) {
    return dialog.error({
      title: '修改失败',
      content: data,
      positiveText: '确定'
    })
  } else {
    message.success('修改成功')
  }
  await loadDataList()
}
async function goMailList(row) {
  mailList.domainId = row.id
  router.push('/mail/list')
}
async function loadUserInfo() {
  const [status, data] = await getUserInfo()
  if (!status) {
    return dialogError(data)
  }
  user.setUserInfo(data)
  return true
}

async function loadMailDomainList() {
  const [status, data] = await listMailDomain()
  if (!status) {
    return dialogError(data)
  }
  mailDomain.domain = data
  return true
}

async function loadDataList() {
  loadingBar.start()
  if (!await loadUserInfo()) return
  if (!await loadMailDomainList()) return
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
    <v-card-title class="page-title">邮箱 域名管理</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn size="large" color="primary" @click="openCreateModal()">创建域名</v-btn>
      </div>
      <v-data-table
        :headers="headers"
        :items="mailDomain.domain"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.ssl="{ item }">
          <v-switch
            :model-value="item.ssl === '1' || item.ssl === 'Y'"
            color="primary"
            density="compact"
            hide-details
            @update:model-value="(value) => updateSSL(item, value)"
          />
        </template>
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="primary" @click="openUpdateModal(item)">编辑</v-btn>
            <v-btn size="small" color="info" @click="goMailList(item)">邮箱列表</v-btn>
            <v-btn size="small" color="error" @click="deleteDomain(item)">删除</v-btn>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>

  <v-dialog v-model="showModal" max-width="440">
    <v-card rounded="lg">
      <v-card-title class="dialog-title">{{ createDomain ? '创建域名' : '编辑域名' }}</v-card-title>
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
            v-model="domainValue"
            label="域名"
            variant="outlined"
            density="comfortable"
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
          <v-text-field
            v-model="domainServer"
            label="服务器"
            variant="outlined"
            density="comfortable"
          />
          <v-text-field
            v-model="domainPort"
            type="number"
            label="端口"
            variant="outlined"
            density="comfortable"
          />
          <div class="d-flex align-center ga-3">
            <span>启用SSL</span>
            <v-switch v-model="domainSSL" color="primary" hide-details density="compact" />
          </div>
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
