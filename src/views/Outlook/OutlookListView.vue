<script setup>
import {
  getUserInfo,
  listOutlookDomain,
  listOutlookList,
} from "@/api/index.js";
import {computed, h, onMounted, onUnmounted, ref} from "vue";
import {event} from "@/utils/event.js";
import {useOutlookDomainStore, useOutlookListStore, useOutlookMessageStore, useUserStore} from "@/stores/index.js";
import {NButton, NFlex, useDialog, useLoadingBar, useMessage} from "naive-ui";
import router from "@/router/index.js";

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()

const user = useUserStore()
const outlookDomain = useOutlookDomainStore()
const outlookList = useOutlookListStore()
const outlookMessage = useOutlookMessageStore()

const columns = [
  {
    title: 'ID',
    key: 'id',
    width: 100,
  },
  {
    title: '自增ID',
    width: 100,
    key: 'ID',
    sorter(rowA, rowB) {
      return rowA.ID - rowB.ID;
    }
  },
  {
    title: '邮箱',
    width: 100,
    key: 'email'
  },
  {
    title: '用户名',
    width: 120,
    key: 'username'
  },
  {
    title: '操作',
    key: 'action',
    width: 250,
    render(row) {
      return h(NFlex, {}, [
          h(NButton, {
            type: 'info',
            onClick() {
              goOutlookMessage(row)
            }
          }, '邮件列表'),
      ])
    }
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
    label: item.name,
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
  <n-card size="large">
    <template #header>
      <n-h1 prefix="bar">Outlook 邮箱列表</n-h1>
    </template>
    <n-flex>
      <n-select @click="loadDataList()" :options="domainSelectOptions" v-model:value="outlookList.domainId"></n-select>
      <n-data-table :columns="columns" :data="outlookList.mail"></n-data-table>
    </n-flex>
  </n-card>
</template>

<style scoped>

</style>