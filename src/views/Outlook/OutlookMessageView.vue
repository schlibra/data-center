<script setup>
import {getUserInfo, listOutlookDomain, listOutlookList, listOutlookMessage} from "@/api/index.js";
import router from "@/router/index.js";
import {computed, onMounted, onUnmounted, ref} from "vue";
import {event} from "@/utils/event.js";
import {useOutlookDomainStore, useOutlookListStore, useOutlookMessageStore, useUserStore} from "@/stores/index.js";
import {useDialog, useLoadingBar} from "naive-ui";

const dialog = useDialog()
const loadingBar = useLoadingBar()

const outlookDomainSelectOptions = computed(() => outlookDomain.domain.map(item => {
  return {
    label: item.name,
    value: item.id
  }
}))
const outlookListSelectOptions = computed(() => outlookList.mail.map(item => {
  return {
    label: item.email,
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
    console.log(outlookList.mail[0])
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
  return html.replace("<head>", `<head><style>html, body {background-color: #cecece !important;}</style>`)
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
  <n-card size="large">
    <template #header>
      <n-h1 prefix="bar">Outlook 邮件管理</n-h1>
    </template>
    <n-form>
      <n-form-item label="域名">
        <n-select @update:value="loadDataList()" v-model:value="outlookList.domainId" :options="outlookDomainSelectOptions" style="max-width: 300px"></n-select>
      </n-form-item>
      <n-form-item label="邮箱">
        <n-select @update:value="loadDataList()" v-model:value="outlookMessage.mailRecord" :options="outlookListSelectOptions" style="max-width: 300px"></n-select>
      </n-form-item>
    </n-form>
    <n-list hoverable clickable bordered>
      <n-list-item v-for="item in outlookMessage.message" :key="item.id" @click="openMessage(item)">
<!--        <n-text>{{JSON.stringify(item)}}</n-text>-->
        <n-thing :title="item.subject" :title-extra="item.sentDateTime" :description="item.preview.substr(1, 100)"></n-thing>
      </n-list-item>
    </n-list>
  </n-card>
  <n-modal v-model:show="showModal">
    <n-card style="max-width: 82vw">
      <template #header>
        <n-h1>邮件详情</n-h1>
      </template>
      <n-descriptions>
        <n-descriptions-item label="主题"><n-text>{{mailSubject}}</n-text></n-descriptions-item>
        <n-descriptions-item label="发件人"><n-text>{{mailFromName}}（{{mailFromAddr}}）</n-text></n-descriptions-item>
        <n-descriptions-item label="时间"><n-text>{{mailDate}}</n-text></n-descriptions-item>
      </n-descriptions>
      <iframe style="width: 80vw; height: calc(100vh - 300px);border: none;" :srcdoc="mailHtml" sandbox="allow-same-origin allow-scripts"></iframe>
      <template #action>
        <n-flex justify="end">
          <n-button size="large" type="primary" @click="showModal = false">关闭</n-button>
        </n-flex>
      </template>
    </n-card>
  </n-modal>
</template>

<style scoped>

</style>