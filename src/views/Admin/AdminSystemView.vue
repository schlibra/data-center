<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { getConfig } from '@/api/config.js'
import { useAdminGroupStore } from '@/stores/index.js'
import { getAdminGroupList, setAdminSettings } from '@/api/index.js'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()
const adminGroup = useAdminGroupStore()
const groupOptions = computed(() => adminGroup.groups.map(item => {
  return {
    title: item.name,
    value: item.id,
  }
}))

const siteName = ref('')
const defaultGroup = ref('')
const registerConfirm = ref(false)

const dialogError = content => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定',
  })
  loadingBar.error()
}
const dialogChangeError = content => {
  dialog.error({
    title: '数据更新失败',
    content,
    positiveText: '确定',
  })
}
async function loadSiteName() {
  let [status, data] = await getConfig('site.name')
  siteName.value = status && data ? data : 'Data-Center'
}
async function loadDefaultGroup() {
  let [status, data] = await getConfig('group.default')
  try {
    data = parseInt(data)
  } catch (e) {}
  defaultGroup.value = status ? data : 1
}
async function loadRegisterConfirm() {
  let [status, data] = await getConfig('register.confirm')
  if (!status) {
    registerConfirm.value = true
  } else {
    registerConfirm.value = data === '1'
  }
}
async function loadGroupList() {
  let [status, data] = await getAdminGroupList()
  if (!status) {
    return dialogError(data)
  }
  adminGroup.groups = data
  return true
}
async function changeSiteName() {
  let [status, data] = await setAdminSettings('site.name', '站点名称', siteName.value)
  if (!status) {
    dialogChangeError(data)
  } else {
    message.success('修改成功')
  }
  await loadDataList()
}
async function changeDefaultGroup() {
  let [status, data] = await setAdminSettings('group.default', '默认用户组', defaultGroup.value + '')
  if (!status) {
    dialogChangeError(data)
  } else {
    message.success('修改成功')
  }
  await loadDataList()
}
async function changeRegisterConfirm(value) {
  let [status, data] = await setAdminSettings('register.confirm', '注册需要确认', value ? '1' : '0')
  if (!status) {
    dialogChangeError(data)
  } else {
    message.success('修改成功')
  }
  await loadDataList()
}
async function loadDataList() {
  loadingBar.start()
  await loadSiteName()
  if (!await loadGroupList()) return
  await loadDefaultGroup()
  await loadRegisterConfirm()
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
    <v-card-text class="pt-5">
      <div class="d-flex flex-column ga-5">
        <div>
          <div class="form-label">站点名称</div>
          <div class="d-flex ga-3 align-center">
            <v-text-field
              v-model="siteName"
              variant="outlined"
              density="comfortable"
              hide-details
              style="max-width: 400px"
            />
            <v-btn @click="changeSiteName" color="primary">保存</v-btn>
          </div>
        </div>

        <div>
          <div class="form-label">默认用户组</div>
          <div class="d-flex ga-3 align-center">
            <v-select
              v-model="defaultGroup"
              :items="groupOptions"
              variant="outlined"
              density="comfortable"
              hide-details
              style="max-width: 400px"
            />
            <v-btn @click="changeDefaultGroup" color="primary">保存</v-btn>
          </div>
        </div>

        <div>
          <div class="form-label">注册需要确认</div>
          <v-switch
            :model-value="registerConfirm"
            color="primary"
            hide-details
            density="compact"
            @update:model-value="changeRegisterConfirm"
          />
        </div>
      </div>
    </v-card-text>
  </v-card>
</template>
