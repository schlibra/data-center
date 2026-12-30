<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import {
  createAdminAutoLogin,
  deleteAdminAutoLogin,
  getAdminAutoLoginList,
  getUserInfo,
  updateAdminAutoLogin
} from '@/api/index.js'
import { useAdminAutoLoginStore, useUserStore } from '@/stores/index.js'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()
const user = useUserStore()
const adminAutoLogin = useAdminAutoLoginStore()

const showModal = ref(false)
const createAutoLogin = ref(false)

const siteTypeOptions = [
  {
    label: '1Panel',
    value: '1panel'
  },
  {
    label: 'v2rayA',
    value: 'v2raya'
  },
  {
    label: '思源笔记',
    value: 'siyuannote'
  },
  {
    label: '青龙面板',
    value: 'qinglong'
  },
  {
    label: 'OpenList',
    value: 'openlist'
  }
]

const autoLoginId = ref('')
const autoLoginName = ref('')
const autoLoginLink = ref('')
const autoLoginType = ref('')
const autoLoginIcon = ref('')
const autoLoginUsername = ref('')
const autoLoginPassword = ref('')

const headers = [
  {
    title: 'ID',
    key: 'id',
    width: 40,
    sortable: false,
  },
  {
    title: '站点名称',
    key: 'name',
    width: 150,
    sortable: false,
  },
  {
    title: '链接',
    key: 'url',
    width: 300,
    sortable: false,
  },
  {
    title: '站点类型',
    key: 'site',
    width: 150,
    sortable: false,
  },
  {
    title: '图标',
    key: 'icon',
    width: 80,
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
    key: 'password',
    width: 350,
    sortable: false,
  },
  {
    title: '操作',
    key: 'action',
    width: 200,
    sortable: false,
  }
]

function openCreateModal() {
  autoLoginId.value = ''
  autoLoginName.value = ''
  autoLoginLink.value = ''
  autoLoginType.value = ''
  autoLoginIcon.value = ''
  autoLoginUsername.value = ''
  autoLoginPassword.value = ''
  createAutoLogin.value = true
  showModal.value = true
}
function openUpdateModal(row) {
  autoLoginId.value = row.id
  autoLoginName.value = row.name
  autoLoginLink.value = row.url
  autoLoginType.value = row.site
  autoLoginIcon.value = row.icon
  autoLoginUsername.value = row.username
  autoLoginPassword.value = row.password
  createAutoLogin.value = false
  showModal.value = true
}
function deleteAutoLogin(row) {
  dialog.info({
    title: '确认删除',
    content: `是否删除站点：${row.name}？`,
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      let [status, data] = await deleteAdminAutoLogin(row.id)
      if (status) {
        message.success('删除成功')
        await loadDataList()
      } else {
        dialog.error({
          title: '删除失败',
          content: data,
          positiveText: '取消'
        })
      }
    }
  })
}
async function submitModal() {
  showModal.value = false
  if (createAutoLogin.value) {
    let [status, data] = await createAdminAutoLogin(autoLoginLink.value, autoLoginType.value, autoLoginIcon.value, autoLoginName.value, autoLoginUsername.value, autoLoginPassword.value)
    if (status) {
      message.success('创建成功')
      await loadDataList()
    } else {
      dialog.error({
        title: '创建失败',
        content: data,
        positiveText: '取消'
      })
    }
  } else {
    let [status, data] = await updateAdminAutoLogin(autoLoginId.value, autoLoginLink.value, autoLoginType.value, autoLoginIcon.value, autoLoginName.value, autoLoginUsername.value, autoLoginPassword.value)
    if (status) {
      message.success('更新成功')
      await loadDataList()
    } else {
      dialog.error({
        title: '更新失败',
        content: data,
        positiveText: '取消'
      })
    }
  }
}
const dialogError = content => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定'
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
async function loadAutoLoginList() {
  let [status, data] = await getAdminAutoLoginList()
  if (!status) {
    return dialogError(data)
  }
  adminAutoLogin.autoLogins = data
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!await loadUserInfo()) return
  if (!await loadAutoLoginList()) return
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
    <v-card-title class="page-title">自动登录（管理员）</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn @click="openCreateModal()" color="primary" size="large">创建登录</v-btn>
      </div>
      <v-data-table
        :headers="headers"
        :items="adminAutoLogin.autoLogins"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.url="{ item }">
          <a :href="item.url" target="_blank" class="table-link">{{ item.url }}</a>
        </template>
        <template #item.icon="{ item }">
          <v-avatar size="36" rounded="lg">
            <img v-if="item.icon" :src="item.icon" alt="" class="avatar-img" />
          </v-avatar>
        </template>
        <template #item.password="{ item }">
          <span class="hide-password d-inline-block text-truncate" style="max-width: 320px">{{ item.password }}</span>
        </template>
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="warning" @click="openUpdateModal(item)">编辑</v-btn>
            <v-btn size="small" color="error" @click="deleteAutoLogin(item)">删除</v-btn>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>

  <v-dialog v-model="showModal" max-width="440">
    <v-card rounded="lg">
      <v-card-title class="dialog-title">{{ createAutoLogin ? '创建' : '编辑' }}自动登录</v-card-title>
      <v-card-text class="pt-4">
        <div class="d-flex flex-column ga-3">
          <v-text-field
            v-if="!createAutoLogin"
            v-model="autoLoginId"
            label="ID"
            variant="outlined"
            density="comfortable"
            disabled
            readonly
          />
          <v-text-field
            v-model="autoLoginName"
            label="站点名称"
            variant="outlined"
            density="comfortable"
          />
          <v-text-field
            v-model="autoLoginLink"
            label="站点链接"
            variant="outlined"
            density="comfortable"
          />
          <v-select
            :items="siteTypeOptions"
            item-title="label"
            item-value="value"
            v-model="autoLoginType"
            label="站点类型"
            variant="outlined"
            density="comfortable"
          />
          <div class="d-flex ga-3 align-center">
            <v-text-field
              v-model="autoLoginIcon"
              label="站点图标"
              variant="outlined"
              density="comfortable"
              hide-details
            />
            <v-avatar size="40" rounded="lg">
              <img v-if="autoLoginIcon" :src="autoLoginIcon" alt="" class="avatar-img" />
            </v-avatar>
          </div>
          <v-text-field
            v-model="autoLoginUsername"
            label="用户名"
            variant="outlined"
            density="comfortable"
          />
          <v-password-input
            v-model="autoLoginPassword"
            label="密码"
            type="password"
            variant="outlined"
            density="comfortable"
          />
        </div>
      </v-card-text>
      <v-card-actions class="pa-4 pt-0 justify-end ga-2">
        <v-btn size="large" variant="text" @click="showModal = false">取消</v-btn>
        <v-btn color="primary" size="large" variant="flat" @click="submitModal()">确定</v-btn>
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

.table-link {
  color: rgb(var(--v-theme-primary));
  text-decoration: none;
}

.table-link:hover {
  text-decoration: underline;
}

.avatar-img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
</style>
