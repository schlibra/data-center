<script setup>
import {
  createMailList,
  deleteMailList,
  getUserInfo,
  listMailDomain,
  listMailList,
  updateMailList
} from '@/api/index.js'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { event } from '@/utils/event.js'
import { useMailDomainStore, useMailListStore, useMailMessageStore, useUserStore } from '@/stores/index.js'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import router from '@/router/index.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()

const user = useUserStore()
const mailDomain = useMailDomainStore()
const mailList = useMailListStore()
const mailMessage = useMailMessageStore()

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
    title: '密码',
    width: 100,
    key: 'password',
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

const domainSelectOptions = computed(() => mailDomain.domain.map(item => {
  return {
    title: `${item.domain}（${item.name}）`,
    value: item.id
  }
}))

const showModal = ref(false)
const createMail = ref(true)
const mailId = ref('')
const mailIId = ref('')
const mailValue = ref('')
const mailUser = ref('')
const mailPassword = ref('')

function openCreateModal() {
  mailId.value = ''
  mailIId.value = ''
  mailValue.value = ''
  mailUser.value = ''
  mailPassword.value = ''
  showModal.value = true
  createMail.value = true
}

function openUpdateModal(row) {
  mailId.value = row.id
  mailIId.value = row.ID
  mailValue.value = row.email
  mailUser.value = row.username
  mailPassword.value = row.password
  showModal.value = true
  createMail.value = false
}
async function submitModal() {
  showModal.value = false
  if (createMail.value) {
    const [status, data] = await createMailList(mailList.domainId, mailValue.value, mailUser.value, mailPassword.value)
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
    const [status, data] = await updateMailList(mailList.domainId, mailId.value, mailValue.value, mailUser.value, mailPassword.value)
    if (!status) {
      dialog.error({
        title: '编辑失败',
        content: data,
        positiveText: '确定'
      })
    } else {
      message.success('编辑成功')
    }
  }
  await loadDataList()
}
function deleteModal(row) {
  dialog.info({
    title: '删除邮箱',
    content: `确定要删除邮箱 ${row.email} 吗？`,
    negativeText: '取消',
    positiveText: '确定',
    async onPositiveClick() {
      const [status, data] = await deleteMailList(mailList.domainId, row.id)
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
function goMailMessage(row) {
  mailMessage.mailRecord = row.id
  router.push('/mail/message')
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
  if (mailDomain.count === 0) {
    return dialog.error({
      title: '没有创建邮箱域名',
      content: '请先创建邮箱域名',
      positiveText: '确定',
      onClose() {
        router.push('/mail/domain')
      },
      onPositiveClick() {
        router.push('/mail/domain')
      }
    })
  }
  return true
}
async function loadMailList() {
  if (mailList.domainId === '') {
    mailList.domainId = mailDomain.domain[0].id
  }
  const [status, data] = await listMailList(mailList.domainId)
  if (!status) {
    return dialogError(data)
  }
  mailList.mail = data
  return true
}

async function loadDataList() {
  loadingBar.start()
  if (!await loadUserInfo()) return
  if (!await loadMailDomainList()) return
  if (!await loadMailList()) return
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
    <v-card-title class="page-title">邮箱 邮箱列表</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-select
          v-model="mailList.domainId"
          :items="domainSelectOptions"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 300px"
          @click="loadDataList()"
          @update:model-value="loadDataList()"
        />
        <v-btn size="large" color="primary" @click="openCreateModal()">创建邮箱</v-btn>
      </div>
      <v-data-table
        :headers="headers"
        :items="mailList.mail"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="primary" @click="openUpdateModal(item)">编辑</v-btn>
            <v-btn size="small" color="info" @click="goMailMessage(item)">邮件列表</v-btn>
            <v-btn size="small" color="error" @click="deleteModal(item)">删除</v-btn>
          </div>
        </template>
      </v-data-table>

      <v-dialog v-model="showModal" max-width="440">
        <v-card rounded="lg">
          <v-card-title class="dialog-title">{{ createMail ? '创建邮箱' : '编辑邮箱' }}</v-card-title>
          <v-card-text class="pt-4">
            <div class="d-flex flex-column ga-3">
              <v-text-field
                v-if="!createMail"
                :model-value="mailId"
                label="ID"
                variant="outlined"
                density="comfortable"
                disabled
                readonly
              />
              <v-text-field
                v-if="!createMail"
                :model-value="mailIId"
                label="自增ID"
                variant="outlined"
                density="comfortable"
                disabled
                readonly
              />
              <v-text-field
                v-model="mailValue"
                label="邮箱"
                variant="outlined"
                density="comfortable"
              />
              <v-text-field
                v-model="mailUser"
                label="用户名"
                variant="outlined"
                density="comfortable"
              />
              <v-text-field
                v-model="mailPassword"
                label="密码"
                variant="outlined"
                density="comfortable"
              />
            </div>
          </v-card-text>
          <v-card-actions class="pa-4 pt-0 justify-end ga-2">
            <v-btn size="large" variant="text" @click="showModal = false">取消</v-btn>
            <v-btn size="large" color="primary" variant="flat" @click="submitModal()">确定</v-btn>
          </v-card-actions>
        </v-card>
      </v-dialog>
    </v-card-text>
  </v-card>
</template>

<style scoped>
.dialog-title {
  font-size: 1.1rem;
  font-weight: 600;
  padding: 20px 24px 0;
}
</style>
