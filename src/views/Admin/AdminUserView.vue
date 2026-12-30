<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import {
  createAdminUser,
  deleteAdminUser,
  getAdminUserList, passwordAdminUser,
  updateAdminUser,
  getUserInfo,
  getAdminGroupList,
} from '@/api'
import { useAdminUserStore, useUserStore, useAdminGroupStore } from '@/stores'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()
const user = useUserStore()
const adminUser = useAdminUserStore()
const adminGroup = useAdminGroupStore()
const groupSelectOptions = computed(() =>
  adminGroup.groups.map((item) => {
    return {
      title: item.name,
      value: item.id,
    }
  }),
)
const showModal = ref(false)
const showPasswordModal = ref(false)
const createUser = ref(true)
const userId = ref('')
const username = ref('')
const password = ref('')
const nickname = ref('')
const userEnable = ref(false)
const userGroup = ref('')

const headers = [
  {
    title: 'ID',
    key: 'id',
    width: 60,
    sortable: false,
  },
  {
    title: '用户名',
    key: 'username',
    width: 100,
    sortable: false,
  },
  {
    title: '昵称',
    key: 'nickname',
    width: 100,
    sortable: false,
  },
  {
    title: '用户组',
    key: 'group_info.name',
    width: 100,
    sortable: false,
  },
  {
    title: '启用',
    key: 'enable',
    width: 100,
    sortable: false,
  },
  {
    title: '操作',
    key: 'action',
    width: 250,
    sortable: false,
  },
]

const dialogError = (content) => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定',
  })
  loadingBar.error()
}
async function loadUserInfo() {
  let [status, data] = await getUserInfo()
  if (!status) {
    return dialogError(data)
  }
  user.setUserInfo(data)
  return true
}
async function loadAdminUserList() {
  let [status, data] = await getAdminUserList()
  if (!status) {
    return dialogError(data)
  }
  adminUser.users = data
  return true
}
async function loadAdminGroupList() {
  let [status, data] = await getAdminGroupList()
  if (!status) {
    return dialogError(data)
  }
  adminGroup.groups = data
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!(await loadUserInfo())) return
  if (!(await loadAdminGroupList())) return
  if (!await loadAdminUserList()) return
  loadingBar.finish()
}
function openPasswordModal(row) {
  userId.value = row.id
  username.value = row.username
  password.value = ''
  showPasswordModal.value = true
}
function openCreateModal() {
  userId.value = ''
  username.value = ''
  nickname.value = ''
  password.value = ''
  userEnable.value = true
  userGroup.value = ''
  createUser.value = true
  showModal.value = true
}
function openUpdateModal(row) {
  userId.value = row.id
  username.value = row.username
  nickname.value = row.nickname
  password.value = row.password
  userEnable.value = row.enable === 1
  userGroup.value = row.group
  createUser.value = false
  showModal.value = true
}
async function submitPassword() {
  showPasswordModal.value = false
  let [status, data] = await passwordAdminUser(userId.value, password.value)
  if (!status) {
    dialog.error({
      title: '用户修改失败',
      content: data,
      positiveText: '确定'
    })
  } else {
    message.success('用户修改成功')
  }
  await loadDataList()
}
async function submitModal() {
  showModal.value = false
  if (createUser.value) {
    let [status, data] = await createAdminUser(
      username.value,
      password.value,
      nickname.value,
      userGroup.value,
      userEnable.value ? 1 : 0,
    )
    if (!status) {
      dialog.error({
        title: '用户创建失败',
        content: data,
        positiveText: '确定',
      })
    } else {
      message.success('用户创建成功')
    }
  } else {
    let [status, data] = await updateAdminUser(
      userId.value,
      nickname.value,
      userGroup.value,
      userEnable.value ? 1 : 0,
    )
    if (!status) {
      dialog.error({
        title: '用户修改失败',
        content: data,
        positiveText: '确定',
      })
    } else {
      message.success('用户修改成功')
    }
  }
  await loadDataList()
}
async function deleteUser(row) {
  dialog.info({
    title: '是否删除',
    content: `是否删除用户${row.username}(${row.id})`,
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      let [status, data] = await deleteAdminUser(row.id)
      if (!status) {
        dialog.error({
          title: '用户删除失败',
          content: data,
          positiveText: '确定',
        })
      } else {
        message.success('用户删除成功')
      }
      await loadDataList()
    },
  })
}
async function updateEnable(row, value) {
  let [status, data] = await updateAdminUser(row.id, row.nickname, row.group, value ? 1 : 0)
  if (!status) {
    dialog.error({
      title: '用户修改失败',
      content: data,
      positiveText: '确定',
    })
  } else {
    message.success('用户修改成功')
  }
  await loadDataList()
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
    <v-card-title class="page-title">管理员 用户管理</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn color="primary" size="large" @click="openCreateModal()">创建用户</v-btn>
      </div>
      <v-data-table
        :headers="headers"
        :items="adminUser.users"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.group_info.name="{ item }">
          {{ item.group_info?.name }}
        </template>
        <template #item.enable="{ item }">
          <v-switch
            :model-value="item.enable === 1"
            color="primary"
            density="compact"
            hide-details
            @update:model-value="(value) => updateEnable(item, value)"
          />
        </template>
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="primary" @click="openUpdateModal(item)">编辑</v-btn>
            <v-btn size="small" color="warning" @click="openPasswordModal(item)">修改密码</v-btn>
            <v-btn size="small" color="error" @click="deleteUser(item)">删除</v-btn>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>

  <v-dialog v-model="showModal" max-width="440">
    <v-card rounded="lg">
      <v-card-title class="dialog-title">{{ createUser ? '创建' : '编辑' }}用户</v-card-title>
      <v-card-text class="pt-4">
        <div class="d-flex flex-column ga-3">
          <v-text-field
            v-if="!createUser"
            :model-value="userId"
            label="ID"
            variant="outlined"
            density="comfortable"
            readonly
            disabled
          />
          <v-text-field
            v-model="username"
            label="用户名"
            variant="outlined"
            density="comfortable"
            :disabled="!createUser"
            :readonly="!createUser"
          />
          <v-text-field
            v-model="nickname"
            label="昵称"
            variant="outlined"
            density="comfortable"
          />
          <v-password-input
            v-if="createUser"
            v-model="password"
            type="password"
            label="密码"
            variant="outlined"
            density="comfortable"
          />
          <div class="d-flex align-center ga-3">
            <span>启用</span>
            <v-switch v-model="userEnable" color="primary" hide-details density="compact" />
          </div>
          <v-select
            v-model="userGroup"
            :items="groupSelectOptions"
            label="用户组"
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

  <v-dialog v-model="showPasswordModal" max-width="440">
    <v-card rounded="lg">
      <v-card-title class="dialog-title">设置密码</v-card-title>
      <v-card-text class="pt-4">
        <div class="d-flex flex-column ga-3">
          <v-text-field
            :model-value="userId"
            label="用户ID"
            variant="outlined"
            density="comfortable"
            readonly
            disabled
          />
          <v-text-field
            v-model="username"
            label="用户名"
            variant="outlined"
            density="comfortable"
            readonly
            disabled
          />
          <v-password-input
            v-model="password"
            label="密码"
            variant="outlined"
            density="comfortable"
          />
        </div>
      </v-card-text>
      <v-card-actions class="pa-4 pt-0 justify-end ga-2">
        <v-btn size="large" variant="text" @click="showPasswordModal = false">取消</v-btn>
        <v-btn size="large" color="primary" variant="flat" @click="submitPassword()">确定</v-btn>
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
