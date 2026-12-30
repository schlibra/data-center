<script setup>
import { createAdminSettings, deleteAdminSettings, getUserInfo, listAdminSettings, updateAdminSettings } from '@/api'
import { useAdminSettingsStore, useUserStore } from '@/stores'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { onMounted, onUnmounted, ref } from 'vue'
import { event } from '@/utils/event.js'

const loadingBar = useLoadingBar()
const dialog = useDialog()
const message = useMessage()
const user = useUserStore()
const adminSettings = useAdminSettingsStore()

const showModal = ref(false)
const createSettings = ref(false)
const settingsId = ref('')
const settingsKey = ref('')
const settingsName = ref('')
const settingsValue = ref('')

const headers = [
  {
    title: 'ID',
    key: 'id',
    width: 70,
    sortable: false,
  },
  {
    title: '设置键名',
    key: 'key',
    width: 150,
    sortable: false,
  },
  {
    title: '设置名称',
    key: 'name',
    width: 150,
    sortable: false,
  },
  {
    title: '设置值',
    key: 'value',
    width: 80,
    sortable: false,
  },
  {
    title: '操作',
    key: 'action',
    width: 150,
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

function openCreateModal() {
  settingsId.value = ''
  settingsKey.value = ''
  settingsName.value = ''
  settingsValue.value = ''
  createSettings.value = true
  showModal.value = true
}
function openUpdateModal(row) {
  settingsId.value = row.id
  settingsKey.value = row.key
  settingsName.value = row.name
  settingsValue.value = row.value
  createSettings.value = false
  showModal.value = true
}
async function submitModal() {
  showModal.value = false
  let status, data
  if (createSettings.value) {
    [status, data] = await createAdminSettings(settingsKey.value, settingsName.value, settingsValue.value)
  } else {
    [status, data] = await updateAdminSettings(settingsId.value, settingsName.value, settingsValue.value)
  }
  const actionText = createSettings.value ? '创建' : '编辑'
  if (!status) {
    dialog.error({
      title: `${actionText}失败`,
      content: data,
      positiveText: '确定',
    })
  } else {
    message.success(`${actionText}成功`)
  }
  await loadDataList()
}
function deleteSettings(row) {
  dialog.info({
    title: '确认删除',
    content: `确认删除设置 ${row.name} 吗？`,
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      let [status, data] = await deleteAdminSettings(row.id)
      if (!status) {
        dialog.error({
          title: '删除失败',
          content: data,
          positiveText: '确定'
        })
      } else {
        message.success(`删除设置 ${row.name} 成功`)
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
async function loadSettingsList() {
  let [status, data] = await listAdminSettings()
  if (!status) {
    return dialogError(data)
  }
  adminSettings.settings = data
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!await loadUserInfo()) return
  if (!await loadSettingsList()) return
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
    <v-card-title class="page-title">管理员 系统设置</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn size="large" color="primary" @click="openCreateModal()">创建设置</v-btn>
      </div>
      <v-data-table
        :headers="headers"
        :items="adminSettings.settings"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="primary" @click="openUpdateModal(item)">编辑</v-btn>
            <v-btn size="small" color="error" @click="deleteSettings(item)">删除</v-btn>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>

  <v-dialog v-model="showModal" max-width="440">
    <v-card rounded="lg">
      <v-card-title class="dialog-title">{{ createSettings ? '创建' : '编辑' }}设置</v-card-title>
      <v-card-text class="pt-4">
        <div class="d-flex flex-column ga-3">
          <v-text-field
            v-if="!createSettings"
            v-model="settingsId"
            label="ID"
            variant="outlined"
            density="comfortable"
            readonly
            disabled
          />
          <v-text-field
            v-model="settingsKey"
            label="设置键名"
            variant="outlined"
            density="comfortable"
            :disabled="!createSettings"
            :readonly="!createSettings"
          />
          <v-text-field
            v-model="settingsName"
            label="设置名称"
            variant="outlined"
            density="comfortable"
          />
          <v-text-field
            v-model="settingsValue"
            label="设置值"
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
</template>

<style scoped>
.dialog-title {
  font-size: 1.1rem;
  font-weight: 600;
  padding: 20px 24px 0;
}
</style>
