<script setup>
import {
  createOpenVPNUser,
  deleteOpenVPNUser,
  getOpenVPNGroupList,
  getOpenVPNUserList,
  getUserInfo,
  updateOpenVPNUser,
} from '@/api/index.js'
import { useOpenVPNGroupStore, useOpenVPNUserStore, useUserStore } from '@/stores/index.js'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { onMounted, onUnmounted, ref } from 'vue'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()

const user = useUserStore()
const openVPNUser = useOpenVPNUserStore()
const openVPNGroup = useOpenVPNGroupStore()

const showModal = ref(false)
const createUser = ref(true)
const userId = ref('')
const username = ref('')
const userpass = ref('')
const userShare = ref(0)
const userEnable = ref(true)
const userGroup = ref([])

const headers = [
  {
    title: 'ID',
    key: 'id',
    width: 50,
    sortable: false,
  },
  {
    title: '用户名',
    key: 'username',
    width: 120,
    sortable: false,
  },
  {
    title: '密码',
    key: 'passwd',
    width: 150,
    sortable: false,
  },
  {
    title: '共享数量',
    key: 'share',
    width: 100,
    sortable: false,
  },
  {
    title: '可用IP',
    key: 'ip',
    width: 100,
    sortable: false,
  },
  {
    title: '连接时间',
    key: 'start_time',
    width: 200,
    sortable: false,
  },
  {
    title: '断开时间',
    key: 'last_offtime',
    width: 200,
    sortable: false,
  },
  {
    title: '启用',
    key: 'enabled',
    width: 50,
    sortable: false,
  },
  {
    title: '操作',
    key: 'action',
    width: 200,
    sortable: false,
  },
]

function availableIP(row) {
  const obj = row.src_addr?.object
  if (obj) {
    return obj
      .map((user_group) => {
        const group = openVPNGroup.groups.find((group) => user_group.gid === `IPGP${group.id}`)
        if (!group) return ''
        return group.group_value
          .map((gv_item) => {
            return gv_item.ip
          })
          .join(', ')
      })
      .join(', ')
  } else {
    return '-'
  }
}
function formatTime(ts) {
  if (!ts) {
    return '-'
  }
  const date = new Date(ts * 1000)
  return date.toLocaleString()
}
function groupLabel(item) {
  return `${item.group_value.map((value) => value.ip).join(', ')} (${item.group_name})`
}

const dialogError = (content) => {
  dialog.error({
    title: '数据获取失败',
    content: content,
    positiveText: '确定',
  })
  loadingBar.error()
}
function openCreateModal() {
  createUser.value = true
  userId.value = ''
  username.value = ''
  userpass.value = ''
  userShare.value = 1
  userEnable.value = true
  userGroup.value = []
  showModal.value = true
}
function openUpdateModal(row) {
  createUser.value = false
  userId.value = row.id
  username.value = row.username
  userpass.value = row.passwd
  userShare.value = row.share
  userEnable.value = row.enabled === 'yes'
  userGroup.value = row.src_addr.object.map((item) => {
    return parseInt(item.gid.replace('IPGP', ''))
  })
  showModal.value = true
}
async function submitModal() {
  showModal.value = false
  const src_addr = {
    object: userGroup.value.map((group_id) => {
      return {
        type: 0,
        gp_name: openVPNGroup.groups.find((item) => item.id === group_id).group_name,
        gid: `IPGP${group_id}`,
      }
    }),
  }
  if (createUser.value) {
    let [status, data] = await createOpenVPNUser(
      username.value,
      userpass.value,
      userEnable.value ? 'yes' : 'no',
      userShare.value,
      src_addr,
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
    let [status, data] = await updateOpenVPNUser(
      userId.value,
      username.value,
      userpass.value,
      userEnable.value ? 'yes' : 'no',
      userShare.value,
      src_addr,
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
function deleteUser(row) {
  dialog.info({
    title: '是否删除',
    content: `是否删除用户 ${row.username} ?`,
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      let [status, data] = await deleteOpenVPNUser(row.id)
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
async function loadOpenVPNGroupList() {
  let [status, data] = await getOpenVPNGroupList()
  if (!status) {
    return dialogError(data)
  }
  openVPNGroup.groups = data.ip_data
  return true
}
async function loadOpenVPNUserList() {
  let [status, data] = await getOpenVPNUserList()
  if (!status) {
    return dialogError(data)
  }
  openVPNUser.users = data.results.data
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!(await loadUserInfo())) return
  if (!(await loadOpenVPNGroupList())) return
  if (!(await loadOpenVPNUserList())) return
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
    <v-card-title class="page-title">OpenVPN 用户管理</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn size="large" color="primary" @click="openCreateModal()">创建用户</v-btn>
      </div>
      <v-data-table
        :headers="headers"
        :items="openVPNUser.users"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.passwd="{ item }">
          <span class="hide-password">{{ item.passwd }}</span>
        </template>
        <template #item.ip="{ item }">
          {{ availableIP(item) }}
        </template>
        <template #item.start_time="{ item }">
          {{ formatTime(item.start_time) }}
        </template>
        <template #item.last_offtime="{ item }">
          {{ formatTime(item.last_offtime) }}
        </template>
        <template #item.enabled="{ item }">
          <v-switch
            :model-value="item.enabled === 'yes'"
            color="primary"
            density="compact"
            hide-details
            disabled
          />
        </template>
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="primary" @click="openUpdateModal(item)">编辑</v-btn>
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
          />
          <v-text-field
            v-model="userpass"
            label="密码"
            type="password"
            variant="outlined"
            density="comfortable"
          />
          <v-text-field
            v-model.number="userShare"
            type="number"
            label="共享数量"
            variant="outlined"
            density="comfortable"
          />
          <div class="d-flex align-center ga-3">
            <span>启用</span>
            <v-switch v-model="userEnable" color="primary" hide-details density="compact" />
          </div>
          <div>
            <div class="form-label">IP组</div>
            <div class="ip-group-list">
              <v-checkbox
                v-for="item in openVPNGroup.groups"
                :key="item.id"
                v-model="userGroup"
                :value="item.id"
                :label="groupLabel(item)"
                color="primary"
                density="compact"
                hide-details
              />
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

<style>
.hide-password {
  filter: blur(5px) opacity(0.8);
  transition: all 5s;
}
.hide-password:hover {
  filter: blur(0) opacity(1);
  transition: all 0.3s;
}
</style>

<style scoped>
.dialog-title {
  font-size: 1.1rem;
  font-weight: 600;
  padding: 20px 24px 0;
}

.ip-group-list {
  height: 100px;
  overflow-y: auto;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-radius: 8px;
  padding: 4px 8px;
}
</style>
