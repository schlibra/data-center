<script setup>
import { getUserInfo, listOutlookDomain, listOutlookList, listOutlookMessage } from '@/api/index.js'
import router from '@/router/index.js'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { event } from '@/utils/event.js'
import { useOutlookDomainStore, useOutlookListStore, useOutlookMessageStore, useUserStore } from '@/stores/index.js'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { copyText } from '@/utils/clipboard.js'

const dialog = useDialog()
const loadingBar = useLoadingBar()
const message = useMessage()

const outlookDomainSelectOptions = computed(() => outlookDomain.domain.map(item => {
  return {
    title: item.name,
    value: item.id
  }
}))
const outlookListSelectOptions = computed(() => outlookList.mail.map(item => {
  return {
    title: item.email,
    value: item.id
  }
}))
const dialogError = content => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定',

  })
  loadingBar.error()
}

const user = useUserStore()
const outlookDomain = useOutlookDomainStore()
const outlookList = useOutlookListStore()
const outlookMessage = useOutlookMessageStore()

const selectedMailAddress = computed(() => {
  return outlookList.mail.find(item => item.id === outlookMessage.mailRecord)?.email || ''
})

async function copyMailAddress() {
  if (!selectedMailAddress.value) return
  const ok = await copyText(selectedMailAddress.value)
  if (ok) {
    message.success('邮箱地址已复制')
  } else {
    message.error('复制失败，请手动复制')
  }
}

const showModal = ref(false)
const mailHtml = ref('')
const mailSubject = ref('')
const mailFromAddr = ref('')
const mailFromName = ref('')
const mailDate = ref('')

function openMessage(item) {
  mailHtml.value = injectStyle(item.body.content)
  mailSubject.value = item.subject
  mailFromAddr.value = item.from.emailAddress.address
  mailFromName.value = item.from.emailAddress.name
  mailDate.value = item.sentDateTime
  showModal.value = true
}

function previewText(item) {
  return (item.preview || '').substr(1, 100)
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
        router.push('/mail/domain')
      },
      onPositiveClick() {
        router.push('/mail/domain')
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
  if (outlookList.count === 0) {
    return dialog.error({
      title: '没有创建邮箱',
      content: '请先创建邮箱',
      positiveText: '确定',
      onClose() {
        router.push('/mail/list')
      },
      onPositiveClick() {
        router.push('/mail/list')
      }
    })
  }
  return true
}
async function loadOutlookMessage() {
  if (outlookMessage.mailRecord === '') {
    outlookMessage.mailRecord = outlookList.mail[0].id
  }
  const [status, data] = await listOutlookMessage(outlookList.domainId, outlookMessage.mailRecord)
  if (!status) {
    return dialogError(data)
  }
  if (data.count === 0) {
    outlookMessage.message = []
  } else {
    outlookMessage.message = data
  }
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!await loadUserInfo()) return
  if (!await loadOutlookDomainList()) return
  if (!await loadOutlookList()) return
  if (!await loadOutlookMessage()) return
  loadingBar.finish()
}

function injectStyle(html) {
  return html.replace('<head>', `<head><style>html, body {background-color: #cecece !important;}</style>`)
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
    <v-card-title class="page-title">Outlook 邮件管理</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-select
          v-model="outlookList.domainId"
          :items="outlookDomainSelectOptions"
          label="域名"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 300px"
          @update:model-value="loadDataList()"
        />
        <v-select
          v-model="outlookMessage.mailRecord"
          :items="outlookListSelectOptions"
          label="邮箱"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 300px"
          @update:model-value="loadDataList()"
        />
        <v-btn
          color="primary"
          variant="tonal"
          prepend-icon="mdi-content-copy"
          :disabled="!selectedMailAddress"
          @click="copyMailAddress()"
        >
          复制邮箱地址
        </v-btn>
      </div>
      <v-list bordered class="mail-list">
        <template v-for="(item, index) in outlookMessage.message" :key="item.id">
          <v-list-item class="py-3" @click="openMessage(item)">
            <template #title>
              <div class="d-flex justify-space-between align-center ga-3">
                <span class="text-truncate">{{ item.subject }}</span>
                <span class="mail-date">{{ item.sentDateTime }}</span>
              </div>
            </template>
            <template #subtitle>
              <span class="mail-desc">{{ previewText(item) }}</span>
            </template>
          </v-list-item>
          <v-divider v-if="index < outlookMessage.message.length - 1" />
        </template>
      </v-list>
    </v-card-text>
  </v-card>

  <v-dialog v-model="showModal" max-width="82vw">
    <v-card rounded="lg">
      <v-card-title class="dialog-title">邮件详情</v-card-title>
      <v-card-text class="pt-4">
        <div class="d-flex flex-column ga-1 mb-3">
          <div><span class="detail-label">主题：</span>{{ mailSubject }}</div>
          <div><span class="detail-label">发件人：</span>{{ mailFromName }}（{{ mailFromAddr }}）</div>
          <div><span class="detail-label">时间：</span>{{ mailDate }}</div>
        </div>
        <iframe class="mail-frame" :srcdoc="mailHtml" sandbox="allow-same-origin allow-scripts"></iframe>
      </v-card-text>
      <v-card-actions class="pa-4 pt-0 justify-end">
        <v-btn size="large" color="primary" variant="flat" @click="showModal = false">关闭</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<style scoped>
.mail-list {
  max-height: calc(100vh - 320px);
  overflow-y: auto;
}

.mail-date {
  font-size: 0.8rem;
  opacity: 0.65;
  flex: none;
}

.mail-desc {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dialog-title {
  font-size: 1.1rem;
  font-weight: 600;
  padding: 20px 24px 0;
}

.detail-label {
  opacity: 0.7;
}

.mail-frame {
  width: 80vw;
  height: calc(100vh - 300px);
  border: none;
  display: block;
}
</style>
