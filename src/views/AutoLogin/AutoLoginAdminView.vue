<script setup>
import {h, onMounted, onUnmounted, ref} from "vue";
import {NA, NAvatar, NButton, NFlex, useDialog, useLoadingBar, useMessage} from "naive-ui";
import {
  createAdminAutoLogin,
  deleteAdminAutoLogin,
  getAdminAutoLoginList,
  getUserInfo,
  updateAdminAutoLogin
} from "@/api/index.js";
import {useAdminAutoLoginStore, useUserStore} from "@/stores/index.js";
import {event} from "@/utils/event.js";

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

const columns = [
  {
    title: 'ID',
    key: 'id',
    width: 40,
    fixed: 'left'
  },
  {
    title: '站点名称',
    key: 'name',
    width: 150
  },
  {
    title: '链接',
    key: 'url',
    width: 300,
    render(row) {
      return h(NA, {
        href: row.url,
        target: '_blank'
      }, row.url)
    }
  },
  {
    title: '站点类型',
    key: 'site',
    width: 150
  },
  {
    title: '图标',
    key: 'icon',
    width: 80,
    render(row) {
      return h(NAvatar, {
        src: row.icon
      })
    }
  },
  {
    title: '用户名',
    key: 'username',
    width: 120
  },
  {
    title: '密码',
    key: 'password',
    width: 350,
    ellipsis: {
      tooltip: true
    },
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
    width: 200,
    fixed: 'right',
    render(row) {
      return h(NFlex, {}, [
          h(NButton, {
            type: 'warning',
            onClick() {
              openUpdateModal(row)
            }
          }, '编辑'),
          h(NButton, {
            type: 'error',
            onClick() {
              deleteAutoLogin(row)
            }
          }, '删除'),
      ])
    }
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
  <n-card size="large">
    <template #header>
      <n-h1 prefix="bar">自动登录（管理员）</n-h1>
    </template>
    <n-flex>
      <n-button @click="openCreateModal()" type="primary" size="large">创建登录</n-button>
      <n-data-table :scroll-x="1400" :columns="columns" :data="adminAutoLogin.autoLogins"></n-data-table>
    </n-flex>
    <n-modal v-model:show="showModal">
      <n-card style="max-width: 400px;" size="large">
        <template #header>
          <n-h1>{{createAutoLogin ? '创建' : '编辑'}}自动登录</n-h1>
        </template>
        <n-form>
          <n-form-item label="ID" v-if="!createAutoLogin">
            <n-input disabled readonly v-model:value="autoLoginId"></n-input>
          </n-form-item>
          <n-form-item label="站点名称">
            <n-input v-model:value="autoLoginName"></n-input>
          </n-form-item>
          <n-form-item label="站点链接">
            <n-input v-model:value="autoLoginLink"></n-input>
          </n-form-item>
          <n-form-item label="站点类型">
            <n-select :options="siteTypeOptions" v-model:value="autoLoginType"></n-select>
          </n-form-item>
          <n-form-item label="站点图标">
            <n-space>
              <n-input v-model:value="autoLoginIcon"></n-input>
              <n-avatar :src="autoLoginIcon"></n-avatar>
            </n-space>
          </n-form-item>
          <n-form-item label="用户名">
            <n-input v-model:value="autoLoginUsername"></n-input>
          </n-form-item>
          <n-form-item label="密码">
            <n-input v-model:value="autoLoginPassword" type="password" show-password-on="click"></n-input>
          </n-form-item>
        </n-form>
        <template #action>
          <n-flex justify="end">
            <n-button size="large" @click="showModal = false">取消</n-button>
            <n-button type="primary" size="large" @click="submitModal()">确定</n-button>
          </n-flex>
        </template>
      </n-card>
    </n-modal>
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