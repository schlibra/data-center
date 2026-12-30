<script setup>
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { useAdminPermissionStore, useUserStore } from '@/stores/index.js'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  createAdminPermission,
  deleteAdminPermission,
  getAdminPermissionList,
  getUserInfo,
  updateAdminPermission,
} from '@/api/index.js'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()
const user = useUserStore()
const adminPermission = useAdminPermissionStore()

const showModal = ref(false)
const createPermission = ref(true)
const isGroup = ref(true)
const permissionId = ref('')
const permissionKey = ref('')
const permissionName = ref('')
const permissionGroup = ref('')

const groupSelectOption = computed(() =>
  adminPermission.permissions.map((item) => {
    return {
      title: `${item.name} (${item.key})`,
      value: item.id,
    }
  }),
)
const permissionTree = computed(() =>
  [...adminPermission.permissions].sort((a, b) => a.id - b.id)
)

const dialogError = (content) => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定',
  })
  loadingBar.error()
}
function openCreateModal() {
  permissionId.value = ''
  permissionKey.value = ''
  permissionName.value = ''
  isGroup.value = true
  permissionGroup.value = ''
  createPermission.value = true
  showModal.value = true
}
function openCreateSubModal(row) {
  permissionId.value = ''
  permissionKey.value = row.key
  permissionName.value = ''
  isGroup.value = false
  permissionGroup.value = row.id
  createPermission.value = true
  showModal.value = true
}
function openUpdateModal(row) {
  permissionId.value = row.id
  permissionKey.value = row.key
  permissionName.value = row.name
  isGroup.value = row.parent === 0
  permissionGroup.value = row.parent
  createPermission.value = false
  showModal.value = true
}
async function submitModal() {
  showModal.value = false
  if (isGroup.value) {
    permissionGroup.value = 0
  }
  if (createPermission.value) {
    let [status, data] = await createAdminPermission(
      permissionKey.value,
      permissionName.value,
      permissionGroup.value,
    )
    if (!status) {
      dialog.error({
        title: '创建失败',
        content: data,
        positiveText: '确定',
      })
    } else {
      message.success('创建成功')
    }
  } else {
    let [status, data] = await updateAdminPermission(
      permissionId.value,
      permissionKey.value,
      permissionName.value,
      permissionGroup.value,
    )
    if (!status) {
      dialog.error({
        title: '修改失败',
        content: data,
        positiveText: '确定',
      })
    } else {
      message.success('修改成功')
    }
  }
  await loadDataList()
}
async function deletePermission(row) {
  dialog.info({
    title: '是否删除权限',
    content: `是否删除权限${row.name}(${row.key})？`,
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      let [status, data] = await deleteAdminPermission(row.id)
      if (!status) {
        dialog.error({
          title: '删除失败',
          content: data,
          positiveText: '确定',
        })
      } else {
        message.success('删除成功')
      }
      await loadDataList()
    },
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
async function loadAdminPermissionList() {
  let [status, data] = await getAdminPermissionList()
  if (!status) {
    return dialogError(data)
  }
  adminPermission.permissions = data
  return true
}

async function loadDataList() {
  loadingBar.start()
  if (!(await loadUserInfo())) return
  if (!(await loadAdminPermissionList())) return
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
    <v-card-title class="page-title">管理员 权限管理</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn @click="openCreateModal()" size="large" color="primary">创建权限</v-btn>
      </div>
      <div class="permission-list">
        <v-card
          v-for="group in permissionTree"
          :key="group.id"
          variant="outlined"
          rounded="lg"
          class="mb-2"
        >
          <div class="d-flex align-center ga-2 pa-2 pl-3">
            <div class="flex-grow-1 font-weight-medium">{{ group.name }} ({{ group.key }})</div>
            <v-btn size="x-small" color="info" @click="openCreateSubModal(group)">添加</v-btn>
            <v-btn size="x-small" color="primary" @click="openUpdateModal(group)">编辑</v-btn>
            <v-btn size="x-small" color="error" @click="deletePermission(group)">删除</v-btn>
          </div>
          <template v-if="group.children && group.children.length">
            <v-divider />
            <div
              v-for="child in group.children"
              :key="child.id"
              class="d-flex align-center ga-2 pa-2 pl-10"
            >
              <div class="flex-grow-1">{{ child.name }} ({{ child.key }})</div>
              <v-btn size="x-small" color="primary" @click="openUpdateModal(child)">编辑</v-btn>
              <v-btn size="x-small" color="error" @click="deletePermission(child)">删除</v-btn>
            </div>
          </template>
        </v-card>
      </div>
    </v-card-text>
  </v-card>

  <v-dialog v-model="showModal" max-width="440">
    <v-card rounded="lg">
      <v-card-title class="page-title">{{ createPermission ? '创建' : '编辑' }}权限</v-card-title>
      <v-card-text class="pt-4">
        <div class="d-flex flex-column ga-3">
          <v-text-field
            v-if="!createPermission"
            :model-value="permissionId"
            label="ID"
            variant="outlined"
            density="comfortable"
            readonly
            disabled
          />
          <v-text-field
            v-model="permissionKey"
            label="Key"
            variant="outlined"
            density="comfortable"
          />
          <v-text-field
            v-model="permissionName"
            label="权限名称"
            variant="outlined"
            density="comfortable"
            @keydown.enter="submitModal()"
          />
          <div class="d-flex align-center ga-3">
            <span>是否为分组</span>
            <v-switch v-model="isGroup" color="primary" hide-details density="compact" />
          </div>
          <v-select
            v-if="!isGroup"
            v-model="permissionGroup"
            :items="groupSelectOption"
            label="分组"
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
.permission-list {
  max-width: 720px;
}
</style>
