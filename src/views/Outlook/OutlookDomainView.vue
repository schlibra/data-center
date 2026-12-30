<script setup>

import {h, onMounted, onUnmounted, ref} from "vue";
import {event} from "@/utils/event.js";
import {createOutlookDomain, deleteOutlookDomain, getUserInfo, listOutlookDomain, updateOutlookDomain} from "@/api/index.js";
import {useOutlookDomainStore, useOutlookListStore, useUserStore} from "@/stores/index.js";
import {NButton, NFlex, NSwitch, useDialog, useLoadingBar, useMessage} from "naive-ui";
import router from "@/router/index.js";

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()

const columns = [
  {
    title: 'ID',
    key: 'id',
    width: 70,
    sorter(rowA, rowB) {
      return rowA.id - rowB.id;
    }
  },
  {
    title: '名称',
    key: 'name',
    width: 100,
  },
  {
    title: '数据表ID',
    key: 'table_id',
    width: 200,
  },
  {
    title: '操作',
    width: 250,
    key: 'action',
    render(row) {
      return h(NFlex, {}, [
          h(NButton, {
            type: 'primary',
            onClick() {
              openUpdateModal(row)
            }
          }, '编辑'),
          h(NButton, {
            type: 'info',
            onClick() {
              goOutlookList(row)
            }
          }, '邮箱列表'),
          h(NButton, {
            type: 'error',
            onClick() {
              deleteDomain(row)
            }
          }, '删除'),
      ])
    }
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
  <n-card size="large">
    <template #header>
      <n-h1 prefix="bar">Outlook 分组管理</n-h1>
    </template>
    <n-flex>
      <n-button size="large" type="primary" @click="openCreateModal()">创建分组</n-button>
      <n-data-table :data="outlookDomain.domain" :columns="columns"></n-data-table>
    </n-flex>
  </n-card>
  <n-modal v-model:show="showModal">
    <n-card size="large" style="max-width: 400px">
      <template #header>
        <n-h1>{{ createDomain ? '创建分组' : '编辑分组' }}</n-h1>
      </template>
      <n-form>
        <n-form-item label="ID" v-if="!createDomain">
          <n-input :value="domainId" disabled readonly></n-input>
        </n-form-item>
        <n-form-item label="名称">
          <n-input v-model:value="domainName"></n-input>
          </n-form-item>
        <n-form-item label="数据表ID">
          <n-input v-model:value="domainTableId"></n-input>
        </n-form-item>
      </n-form>
      <template #action>
        <n-flex justify="end">
          <n-button size="large" @click="showModal = true">取消</n-button>
          <n-button size="large" type="primary" @click="submitModal">确定</n-button>
        </n-flex>
      </template>
    </n-card>
  </n-modal>
</template>

<style scoped>

</style>