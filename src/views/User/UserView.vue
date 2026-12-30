<script setup>
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { onMounted, onUnmounted, ref } from 'vue'
import router from '@/router'
import { useTokenStore, useUserStore } from '@/stores'
import { getUserInfo, logoutUser, setUserPassword, updateUser } from '@/api'
import { event } from '@/utils/event.js'

const loadingBar = useLoadingBar()
const dialog = useDialog()
const message = useMessage()
const user = useUserStore()
const token = useTokenStore()
const password = ref('')

const dialogError = (data) => {
  dialog.error({
    title: '数据获取失败',
    content: data,
    positiveText: '确定',
  })
  loadingBar.error()
}
async function updateUserInfo() {
  let [status, data] = await updateUser(user.nickname)
  if (!status) {
    return dialog.error({
      title: '修改失败',
      content: data,
      positiveText: '确定'
    })
  }
  message.success('修改成功')
  await loadDataList()
}
async function updateUserPassword() {
  let [status, data] = await setUserPassword(password.value)
  if (!status) {
    return dialog.error({
      title: '修改失败',
      content: data,
      positiveText: '确定'
    })
  }
  dialog.success({
    title: '修改成功',
    content: data,
    positiveText: '去登录',
    onPositiveClick() {
      router.push('/login')
    },
    closable: false,
    closeFocusable: false,
    closeOnEsc: false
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
async function logout() {
  dialog.info({
    title: '是否退出',
    content: '是否退出登录',
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      await logoutUser()
      token.token = ''
      router.push('/login')
    }
  })
}
async function loadDataList() {
  loadingBar.start()
  if (!await loadUserInfo()) return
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
    <v-card-title class="page-title">用户中心</v-card-title>
    <v-card-text class="pt-5">
      <div class="d-flex flex-column ga-4">
        <v-text-field
          :model-value="user.userId"
          label="用户ID"
          variant="outlined"
          density="comfortable"
          readonly
          disabled
        />
        <v-text-field
          :model-value="user.username"
          label="用户名"
          variant="outlined"
          density="comfortable"
          readonly
          disabled
        />
        <div class="d-flex ga-3 align-center">
          <v-text-field
            v-model="user.nickname"
            label="昵称"
            variant="outlined"
            density="comfortable"
            hide-details
            @keydown.enter="updateUserInfo()"
          />
          <v-btn color="primary" size="large" @click="updateUserInfo()">修改昵称</v-btn>
        </div>
        <v-text-field
          :model-value="user.groupName"
          label="用户组"
          variant="outlined"
          density="comfortable"
          readonly
          disabled
        />
        <div v-if="!user.isAdmin">
          <div class="form-label">用户权限</div>
          <v-list density="compact" border rounded="lg" class="permission-list">
            <v-list-item
              v-for="item in user.permissionList"
              :key="item.key"
              :title="item.name"
              :subtitle="item.key"
            />
          </v-list>
        </div>
        <div class="d-flex ga-3 align-center">
          <v-password-input
            v-model="password"
            type="password"
            label="密码"
            placeholder="设置密码"
            variant="outlined"
            density="comfortable"
            hide-details
            autocomplete="new-password"
            @keydown.enter="updateUserPassword()"
          />
          <v-btn color="warning" size="large" @click="updateUserPassword()">修改密码</v-btn>
        </div>
      </div>
    </v-card-text>
    <v-card-actions class="px-4 pb-4">
      <v-btn color="error" variant="flat" @click="logout()">退出登录</v-btn>
    </v-card-actions>
  </v-card>
</template>

<style scoped>
.permission-list {
  max-height: 320px;
  overflow-y: auto;
}
</style>
