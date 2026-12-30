<script setup>
import { ref } from 'vue'
import { useDialog, useMessage } from '@/utils/feedback.js'
import { encrypt } from '@/utils'
import router from '@/router'
import { registerKey, registerUser } from '@/api'

const dialog = useDialog()
const message = useMessage()

const usernameRef = ref(null)
const passwordRef = ref(null)
const confirmPasswordRef = ref(null)
const nicknameRef = ref(null)

const username = ref('')
const password = ref('')
const confirmPassword = ref('')
const nickname = ref('')

const loading = ref(false)

const doRegister = async () => {
  loading.value = true
  if (password.value !== confirmPassword.value) {
    loading.value = false
    return dialog.error({
      title: '注册失败',
      content: '两次密码不一致',
      positiveText: '确定',
      onPositiveClick() {
        usernameRef.value?.focus()
      },
    })
  }
  let [status, data] = await registerKey(username.value)
  if (!status) {
    loading.value = false
    return dialog.error({
      title: '注册失败',
      content: data,
      positiveText: '确定',
      onPositiveClick() {
        usernameRef.value?.focus()
      },
    })
  }
  ;[status, data] = encrypt(password.value, data.public_key)
  if (!status) {
    loading.value = false
    return dialog.error({
      title: '注册失败',
      content: data,
      positiveText: '确定',
      onPositiveClick() {
        usernameRef.value?.focus()
      },
    })
  }
  ;[status, data] = await registerUser(username.value, data, nickname.value)
  if (!status) {
    loading.value = false
    return dialog.error({
      title: '注册失败',
      content: data,
      positiveText: '确定',
      onPositiveClick() {
        usernameRef.value?.focus()
      },
    })
  }
  message.success('注册成功')
  setTimeout(() => {
    router.push('/login')
  }, 1500)
}
function goLogin() {
  router.push('/login')
}
</script>

<template>
  <div class="d-flex justify-center">
    <v-card class="register-card" rounded="lg" elevation="4" max-width="400" width="100%" :loading="loading">
      <v-card-title class="page-title">注册账号</v-card-title>
      <v-card-text class="pt-5">
        <div class="d-flex flex-column ga-4">
          <v-text-field
            v-model="username"
            ref="usernameRef"
            label="用户名"
            variant="outlined"
            density="comfortable"
            autocomplete="username"
            @keydown.enter="passwordRef?.focus()"
          />
          <v-password-input
            v-model="password"
            ref="passwordRef"
            label="密码"
            type="password"
            variant="outlined"
            density="comfortable"
            autocomplete="new-password"
            @keydown.enter="confirmPasswordRef?.focus()"
          />
          <v-password-input
            v-model="confirmPassword"
            ref="confirmPasswordRef"
            label="确认密码"
            type="password"
            variant="outlined"
            density="comfortable"
            autocomplete="new-password"
            @keydown.enter="nicknameRef?.focus()"
          />
          <v-text-field
            v-model="nickname"
            ref="nicknameRef"
            label="昵称"
            variant="outlined"
            density="comfortable"
            @keydown.enter="doRegister()"
          />
        </div>
      </v-card-text>
      <v-card-actions class="px-4 pb-6 ga-3">
        <v-btn color="primary" size="large" :loading="loading" @click="doRegister()">注册</v-btn>
        <v-btn color="info" size="large" variant="tonal" @click="goLogin()">去登录</v-btn>
      </v-card-actions>
    </v-card>
  </div>
</template>

<style scoped>
.register-card {
  margin-top: 10%;
}
</style>
