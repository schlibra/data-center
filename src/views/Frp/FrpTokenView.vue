<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import router from '@/router'
import {
  createFrpToken,
  deleteFrpToken,
  generateFrpToken,
  getFrpTokenList,
  updateFrpToken,
  getUserInfo, getFrpInfo,
} from '@/api'
import { useFrpTokenStore, useFrpConfigStore, useUserStore } from '@/stores'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()
const user = useUserStore()
const frpToken = useFrpTokenStore()
const frpConfig = useFrpConfigStore()

const showModal = ref(false)
const createToken = ref(true)
const createTokenId = ref('')
const createTokenName = ref('')
const createTokenValue = ref('')
let tokenRow = {}

const enableFilter = ref('')
const enableOptions = [
  { title: '全部', value: '' },
  { title: '启用', value: '1' },
  { title: '禁用', value: '0' },
]

const headers = [
  {
    title: 'ID',
    key: 'id',
    width: 60,
    sort: (rowA, rowB) => rowA.id - rowB.id,
  },
  {
    title: '名称',
    key: 'name',
    width: 100,
  },
  {
    title: 'Token',
    key: 'token',
    width: 200,
  },
  {
    title: '启用',
    key: 'enable',
    width: 120,
    sort: (rowA, rowB) => rowA.enable - rowB.enable,
  },
  {
    title: '操作',
    key: 'action',
    width: 400,
    sortable: false,
  },
]

const filteredTokens = computed(() =>
  frpToken.tokens.filter(
    (row) => enableFilter.value === '' || String(row.enable) === enableFilter.value
  )
)

const goConfig = (row) => {
  frpConfig.setAuth(row.name, row.token)
  router.push('/frp/config')
}
const changeEnable = async (row, value) => {
  let [status, data] = await updateFrpToken(row.id, row.name, value ? 1 : 0)
  if (!status) {
    return dialog.error({
      title: '数据修改失败',
      content: data,
      positiveText: '确定',
    })
  }
  message.success('修改成功')
  await loadDataList()
}

const dialogError = (msg) => {
  dialog.error({
    title: '数据获取失败',
    content: msg,
    positiveText: '确定',
  })
  loadingBar.error()
}

async function loadFrpTokenList() {
  let [status, data] = await getFrpTokenList()
  if (!status) {
    return dialogError(data)
  }
  frpToken.tokens = data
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
async function loadFrpInfo() {
  const [status, data] = await getFrpInfo()
  if (status) {
    frpConfig.info = data
    return true
  } else {
    return dialogError(data)
  }
}
async function generateToken(row) {
  dialog.info({
    title: '是否生成Token',
    content: `是否重新生成Token: "${row.name}？"`,
    negativeText: '取消',
    positiveText: '确定',
    async onPositiveClick() {
      let [status, data] = await generateFrpToken(row.id)
      if (!status) {
        dialog.error({
          title: '生成失败',
          content: data,
          negativeText: '确定',
        })
      } else {
        message.success('生成成功')
      }
      await loadDataList()
    },
  })
}

async function deleteToken(row) {
  dialog.info({
    title: '是否删除',
    content: `是否删除Token: "${row.name}？"`,
    negativeText: '取消',
    positiveText: '确定',
    async onPositiveClick() {
      let [status, data] = await deleteFrpToken(row.id)
      if (!status) {
        dialog.error({
          title: '删除失败',
          content: data,
          negativeText: '确定',
        })
      } else {
        message.success('删除成功')
      }
      await loadDataList()
    },
  })
}

function openCreateModal() {
  createTokenId.value = ''
  createTokenName.value = ''
  createTokenValue.value = ''
  createToken.value = true
  showModal.value = true
}
function openUpdateModal(row) {
  createToken.value = false
  createTokenId.value = row.id
  createTokenName.value = row.name
  createTokenValue.value = row.token
  showModal.value = true
  tokenRow = row
}

async function submitModal() {
  showModal.value = false
  if (createToken.value) {
    let [status, data] = await createFrpToken(createTokenName.value)
    if (!status) {
      return dialog.error({
        title: '创建失败',
        content: data,
        negativeText: '确定',
      })
    }
    message.success('创建成功')
  } else {
    let [status, data] = await updateFrpToken(
      createTokenId.value,
      createTokenName.value,
      tokenRow.enable,
    )
    if (!status) {
      return dialog.error({
        title: '修改失败',
        content: data,
        negativeText: '确定',
      })
    }
    message.success('修改成功')
  }
  await loadDataList()
}

async function loadDataList() {
  loadingBar.start()
  if (!(await loadUserInfo())) return
  if (!(await loadFrpTokenList())) return
  if (!await loadFrpInfo()) return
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
    <v-card-title class="page-title">Frp Token管理</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn color="primary" size="large" @click="openCreateModal()">创建Token</v-btn>
        <v-spacer />
        <v-select
          v-model="enableFilter"
          :items="enableOptions"
          label="状态"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 160px"
        />
      </div>
      <v-data-table
        :headers="headers"
        :items="filteredTokens"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.name="{ item }">
          <span class="d-inline-block text-truncate" style="max-width: 180px">{{ item.name }}</span>
        </template>
        <template #item.token="{ item }">
          <span class="d-inline-block text-truncate" style="max-width: 260px">{{ item.token }}</span>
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
            <v-btn size="small" color="info" @click="goConfig(item)">生成配置</v-btn>
            <v-btn size="small" color="error" @click="deleteToken(item)">删除</v-btn>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>

  <v-dialog v-model="showModal" max-width="420">
    <v-card rounded="lg">
      <v-card-title class="dialog-title">{{ createToken ? '创建' : '编辑' }}Token</v-card-title>
      <v-card-text class="pt-4">
        <div class="d-flex flex-column ga-3">
          <v-text-field
            v-if="!createToken"
            :model-value="createTokenId"
            label="ID"
            variant="outlined"
            density="comfortable"
            disabled
            readonly
          />
          <v-text-field
            v-model="createTokenName"
            label="名称"
            variant="outlined"
            density="comfortable"
            @keydown.enter="submitModal()"
          />
          <v-text-field
            v-if="!createToken"
            :model-value="createTokenValue"
            label="Token"
            variant="outlined"
            density="comfortable"
            disabled
            readonly
          />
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
