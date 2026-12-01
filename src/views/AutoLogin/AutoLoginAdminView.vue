<script setup>
import {h, onMounted} from "vue";
import {NA, NAvatar, NButton, NFlex, useDialog, useLoadingBar} from "naive-ui";
import {getAdminAutoLoginList, getUserInfo} from "@/api/index.js";
import {useAdminAutoLoginStore, useUserStore} from "@/stores/index.js";

const dialog = useDialog()
const loadingBar = useLoadingBar()
const user = useUserStore()
const adminAutoLogin = useAdminAutoLoginStore()

const columns = [
  {
    title: 'ID',
    key: 'id',
  },
  {
    title: '链接',
    key: 'url',
    render(row) {
      return h(NA, {
        href: row.url,
        target: '_blank'
      }, row.url)
    }
  },
  {
    title: '站点类型',
    key: 'site'
  },
  {
    title: '图片',
    key: 'icon',
    render(row) {
      return h(NAvatar, {
        src: row.icon
      })
    }
  },
  {
    title: '站点名称',
    key: 'name'
  },
  {
    title: '用户名',
    key: 'username'
  },
  {
    title: '密码',
    key: 'password',
    render(row) {
      return h(
          'span',
          {
            class: 'hide-password',
          },
          row.password,
      )
    },
  },
  {
    title: '操作',
    key: 'action',
    render(row) {
      return h(NFlex, {}, [
          h(NButton, {type: 'warning'}, '编辑'),
          h(NButton, {type: 'error'}, '删除'),
      ])
    }
  }
]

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

onMounted(() => {
  loadDataList()
})
</script>

<template>
  <n-card size="large">
    <template #header>
      <n-h1 prefix="bar">自动登录（管理员）</n-h1>
    </template>
    <n-flex>
      <n-button type="primary" size="large">创建登录</n-button>
      <n-data-table :columns="columns" :data="adminAutoLogin.autoLogins"></n-data-table>
    </n-flex>
  </n-card>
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