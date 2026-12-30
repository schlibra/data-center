<script setup>
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  createAdminGroup, deleteAdminGroup,
  getAdminGroupList,
  getAdminPermissionList,
  getUserInfo,
  updateAdminGroup,
} from '@/api'
import { useAdminGroupStore, useAdminPermissionStore, useUserStore } from '@/stores'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()
const user = useUserStore()
const adminGroup = useAdminGroupStore()
const adminPermission = useAdminPermissionStore()

const showModal = ref(false)
const createGroup = ref(true)
const groupId = ref('')
const groupName = ref('')
const groupAdmin = ref(false)
const permission = ref([])

const permissionTree = computed(() =>
  adminPermission.permissions.map((item) => {
    return {
      label: item.name,
      key: item.id,
      disabled: true,
      children: item.children.map((item) => {
        return {
          label: item.name,
          key: item.id,
        }
      }),
    }
  }).sort((a, b) => a.key - b.key),
)
const dialogError = (content) => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定',
  })
  loadingBar.error()
}
const headers = [
  {
    title: 'ID',
    key: 'id',
    width: 60,
    sortable: false,
  },
  {
    title: '用户组名',
    key: 'name',
    width: 100,
    sortable: false,
  },
  {
    title: '管理员',
    key: 'admin',
    width: 100,
    sortable: false,
  },
  {
    title: '权限数量',
    key: 'permission',
    width: 100,
    sortable: false,
  },
  {
    title: '操作',
    key: 'action',
    width: 150,
    sortable: false,
  },
]

function permissionCount(row) {
  try {
    let permissionList = JSON.parse(row.permission)
    return permissionList.length
  } catch (e) {
    return 0
  }
}

function openCreateModal() {
  groupId.value = ''
  groupName.value = ''
  groupAdmin.value = false
  permission.value = []
  createGroup.value = true
  showModal.value = true
}
function openUpdateModal(row) {
  groupId.value = row.id
  groupName.value = row.name
  groupAdmin.value = row.admin === 1
  try {
    permission.value = JSON.parse(row.permission)
  } catch (e) {
    permission.value = []
  }
  createGroup.value = false
  showModal.value = true
}
async function submitModal() {
  showModal.value = false
  let _permission
  try {
    _permission = JSON.stringify(permission.value)
  } catch (e) {
    _permission = '[]'
  }
  if (createGroup.value) {
    let [status, data] = await createAdminGroup(
      groupName.value,
      groupAdmin.value ? 1 : 0,
      _permission,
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
    let [status, data] = await updateAdminGroup(
      groupId.value,
      groupName.value,
      groupAdmin.value ? 1 : 0,
      _permission,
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
function deleteGroup(row) {
  dialog.info({
    title: '是否删除',
    content: `是否删除用户组${row.name}？`,
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      let [status, data] = await deleteAdminGroup(row.id)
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
async function loadUserInfo() {
  let [status, data] = await getUserInfo()
  if (!status) {
    return dialogError(data)
  }
  user.setUserInfo(data)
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
  if (!(await loadAdminGroupList())) return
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
    <v-card-title class="page-title">管理员 用户组管理</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn size="large" color="primary" @click="openCreateModal()">创建用户组</v-btn>
      </div>
      <v-data-table
        :headers="headers"
        :items="adminGroup.groups"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.admin="{ item }">
          <v-switch
            :model-value="item.admin === 1"
            color="primary"
            density="compact"
            hide-details
            disabled
          />
        </template>
        <template #item.permission="{ item }">
          {{ permissionCount(item) }}
        </template>
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="primary" @click="openUpdateModal(item)">编辑</v-btn>
            <v-btn size="small" color="error" @click="deleteGroup(item)">删除</v-btn>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>

  <v-dialog v-model="showModal" max-width="480">
    <v-card rounded="lg">
      <v-card-title class="dialog-title">{{ createGroup ? '创建' : '编辑' }}用户组</v-card-title>
      <v-card-text class="pt-4">
        <div class="d-flex flex-column ga-3">
          <v-text-field
            v-if="!createGroup"
            :model-value="groupId"
            label="ID"
            variant="outlined"
            density="comfortable"
            disabled
            readonly
          />
          <v-text-field
            v-model="groupName"
            label="用户组名"
            variant="outlined"
            density="comfortable"
          />
          <div class="d-flex align-center ga-3">
            <span>管理员</span>
            <v-switch v-model="groupAdmin" color="primary" hide-details density="compact" />
          </div>
          <div>
            <div class="form-label">权限</div>
            <div class="permission-tree">
              <div v-for="group in permissionTree" :key="group.key" class="permission-group">
                <div class="d-flex align-center ga-2">
                  <v-checkbox-btn :model-value="true" color="primary" density="compact" hide-details disabled />
                  <span class="font-weight-medium">{{ group.label }}</span>
                </div>
                <div class="permission-children">
                  <v-checkbox
                    v-for="child in group.children"
                    :key="child.key"
                    v-model="permission"
                    :value="child.key"
                    :label="child.label"
                    color="primary"
                    density="compact"
                    hide-details
                  />
                </div>
              </div>
            </div>
          </div>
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

.permission-tree {
  max-height: calc(100vh - 600px);
  min-height: 120px;
  overflow-y: auto;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-radius: 8px;
  padding: 8px 12px;
}

.permission-group + .permission-group {
  margin-top: 8px;
}

.permission-children {
  padding-left: 28px;
  display: flex;
  flex-direction: column;
}
</style>
