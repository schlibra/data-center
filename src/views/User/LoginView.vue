<script setup>
import { onMounted, ref } from 'vue'
import { useDialog, useMessage } from '@/utils/feedback.js'
import { encrypt } from '@/utils'
import router from '@/router'
import { loginKey, loginUser } from '@/api'
import { useTokenStore } from '@/stores'

const message = useMessage()
const dialog = useDialog()
const token = useTokenStore()
const loading = ref(false)

const usernameRef = ref(null)
const passwordRef = ref(null)

const username = ref('')
const password = ref('')

const dialogError = (msg) => {
  dialog.error({
    title: '登录失败',
    content: msg,
    positiveText: '确定',
    onPositiveClick() {
      usernameRef.value?.focus()
    },
  })
}

const doLogin = async () => {
  loading.value = true
  let [status, data] = await loginKey(username.value)
  if (!status) {
    loading.value = false
    return dialogError(data)
  }
  ;[status, data] = encrypt(password.value, data.public_key)
  if (!status) {
    loading.value = false
    return dialogError(data)
  }
  ;[status, data] = await loginUser(username.value, data)
  if (status) {
    message.success('登录成功')
    token.token = data.token
    setTimeout(() => {
      router.push('/')
    }, 1500)
  } else {
    loading.value = false
    dialogError(data)
  }
}
onMounted(() => {
  usernameRef.value?.focus()
})
</script>

<template>
  <div class="d-flex justify-center">
    <v-card class="login-card" rounded="lg" elevation="4" max-width="400" width="100%">
      <v-card-title class="page-title">登录账号</v-card-title>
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
            variant="outlined"
            density="comfortable"
            autocomplete="current-password"
            @keydown.enter="doLogin()"
          />
        </div>
      </v-card-text>
      <v-card-actions class="justify-center pb-6 ga-3">
        <v-btn color="primary" size="large" :loading="loading" @click="doLogin()">登录</v-btn>
        <v-btn color="info" size="large" variant="tonal" @click="router.push('/register')">去注册</v-btn>
      </v-card-actions>
    </v-card>
  </div>
</template>

<style scoped>
.login-card {
  margin-top: 10%;
}
</style>
