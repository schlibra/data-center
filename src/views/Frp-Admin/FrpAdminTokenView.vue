<script setup>
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import {
  createFrpAdminToken,
  deleteFrpAdminToken,
  generateFrpAdminToken,
  getAdminUserList,
  getFrpAdminTokenList,
  getUserInfo,
  updateFrpAdminToken,
} from '@/api'
import { useAdminUserStore, useFrpAdminTokenStore, useUserStore } from '@/stores/'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()
const frpAdminToken = useFrpAdminTokenStore()
const adminUser = useAdminUserStore()
const user = useUserStore()

const showModal = ref(false)
const createToken = ref(true)
const tokenId = ref('')
const tokenName = ref('')
const tokenUser = ref('')
const tokenEnable = ref(true)
const tokenValue = ref('')

const userSelectOption = computed(() =>
  adminUser.users.map((item) => {
    return {
      title: `${item.username}(${item.nickname})`,
      value: item.id,
    }
  }),
)

const userFilter = ref('')
const enableFilter = ref('')
const userFilterOptions = computed(() => [
  { title: '全部', value: '' },
  ...adminUser.users.map((item) => ({
    title: `${item.username}(${item.nickname})`,
    value: item.id,
  })),
])
const enableOptions = [
  { title: '全部', value: '' },
  { title: '启用', value: 1 },
  { title: '禁用', value: 0 },
]
const filteredTokens = computed(() =>
  frpAdminToken.tokens.filter((row) => {
    if (userFilter.value !== '' && row.user_info?.id !== userFilter.value) return false
    if (enableFilter.value !== '' && Number(row.enable) !== Number(enableFilter.value)) return false
    return true
  })
)

const headers = [
  {
    title: 'ID',
    key: 'id',
    width: 60,
    sort: (row1, row2) => row1.id - row2.id,
  },
  {
    title: '名称',
    key: 'name',
    width: 200,
    sortable: false,
  },
  {
    title: 'Token',
    key: 'token',
    width: 200,
    sortable: false,
  },
  {
    title: '用户',
    key: 'user',
    width: 150,
    sort: (rowA, rowB) => (rowA.user_info?.id ?? 0) - (rowB.user_info?.id ?? 0),
  },
  {
    title: '启用',
    key: 'enable',
    width: 120,
    sort: (row1, row2) => row1.enable - row2.enable,
  },
  {
    title: '操作',
    key: 'action',
    width: 260,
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
function openCreateModal() {
  tokenId.value = ''
  tokenName.value = ''
  tokenUser.value = ''
  tokenValue.value = ''
  tokenEnable.value = true
  createToken.value = true
  showModal.value = true
}
function openUpdateModal(row) {
  tokenId.value = row.id
  tokenName.value = row.name
  tokenUser.value = row.user
  tokenValue.value = row.token
  tokenEnable.value = row.enable === 1
  createToken.value = false
  showModal.value = true
}
async function submitModal() {
  showModal.value = false
  if (createToken.value) {
    let [status, data] = await createFrpAdminToken(tokenName.value, tokenUser.value)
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
    let [status, data] = await updateFrpAdminToken(
      tokenId.value,
      tokenName.value,
      tokenUser.value,
      tokenEnable.value ? 1 : 0,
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
async function generateToken(row) {
  dialog.info({
    title: '是否生成Token',
    content: `是否重新生成Token: "${row.name}？"`,
    negativeText: '取消',
    positiveText: '确定',
    async onPositiveClick() {
      let [status, data] = await generateFrpAdminToken(row.id)
      if (!status) {
        dialog.error({
          title: '生成失败',
          content: data,
          negativeText: '确定',
        })
      }
      message.success('生成成功')
      await loadDataList()
    },
  })
}
async function changeEnable(row, value) {
  let [status, data] = await updateFrpAdminToken(row.id, row.name, row.user, value ? 1 : 0)
  if (!status) {
    dialog.error({
      title: '修改失败',
      content: data,
      positiveText: '确定'
    })
  } else {
    message.success('修改成功')
  }
  await loadDataList()
}
async function deleteToken(row) {
  dialog.info({
    title: '是否删除',
    content: `是否删除Token: "${row.name}？"`,
    negativeText: '取消',
    positiveText: '确定',
    async onPositiveClick() {
      let [status, data] = await deleteFrpAdminToken(row.id)
      if (!status) {
        dialog.error({
          title: '删除失败',
          content: data,
          negativeText: '确定',
        })
      }
      message.success('删除成功')
      await loadDataList()
    },
  })
}
async function loadFrpAdminTokenList() {
  let [status, data] = await getFrpAdminTokenList()
  if (!status) {
    return dialogError(data)
  }
  frpAdminToken.tokens = data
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
async function loadUserInfo() {
  let [status, data] = await getUserInfo()
  if (!status) {
    return dialogError(data)
  }
  user.setUserInfo(data)
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!await loadUserInfo()) return
  if (!await loadAdminUserList()) return
  if (!await loadFrpAdminTokenList()) return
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
    <v-card-title class="page-title">Frp Token管理（管理员）</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn color="primary" size="large" @click="openCreateModal()">创建Token</v-btn>
        <v-spacer />
        <v-select
          v-model="userFilter"
          :items="userFilterOptions"
          label="用户"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 220px"
        />
        <v-select
          v-model="enableFilter"
          :items="enableOptions"
          label="状态"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 140px"
        />
      </div>
      <v-data-table
        :headers="headers"
        :items="filteredTokens"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.user="{ item }">
          {{ item.user_info?.username }} ( {{ item.user_info?.nickname }} )
        </template>
        <template #item.enable="{ item }">
          <v-switch
            :model-value="item.enable === 1"
            color="primary"
            density="compact"
            hide-details
            @update:model-value="(value) => changeEnable(item, value)"
          />
        </template>
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="primary" @click="openUpdateModal(item)">编辑</v-btn>
            <v-btn size="small" color="warning" @click="generateToken(item)">生成Token</v-btn>
            <v-btn size="small" color="error" @click="deleteToken(item)">删除</v-btn>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>

  <v-dialog v-model="showModal" max-width="440">
    <v-card rounded="lg">
      <v-card-title class="dialog-title">{{ createToken ? '创建' : '编辑' }}Token</v-card-title>
      <v-card-text class="pt-4">
        <div class="d-flex flex-column ga-3">
          <v-text-field
            v-if="!createToken"
            :model-value="tokenId"
            label="ID"
            variant="outlined"
            density="comfortable"
            disabled
            readonly
          />
          <v-text-field
            v-model="tokenName"
            label="名称"
            variant="outlined"
            density="comfortable"
          />
          <v-select
            v-model="tokenUser"
            :items="userSelectOption"
            label="用户"
            variant="outlined"
            density="comfortable"
          />
          <v-text-field
            v-if="!createToken"
            :model-value="tokenValue"
            label="Token"
            variant="outlined"
            density="comfortable"
            readonly
            disabled
          />
          <div class="d-flex align-center ga-3">
            <span>启用</span>
            <v-switch v-model="tokenEnable" color="primary" hide-details density="compact" />
          </div>
        </div>
      </v-card-text>
      <v-card-actions class="pa-4 pt-0 justify-end ga-2">
        <v-btn variant="text" @click="showModal = false">取消</v-btn>
        <v-btn color="primary" variant="flat" @click="submitModal()">确定</v-btn>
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
