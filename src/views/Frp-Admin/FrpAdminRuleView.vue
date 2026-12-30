<script setup>
import {
  useAdminUserStore,
  useFrpAdminRuleStore,
  useFrpAdminTokenStore,
  useUserStore,
} from '@/stores'
import {
  createFrpAdminRule,
  deleteFrpAdminRule,
  getAdminUserList,
  getFrpAdminRuleList,
  getFrpAdminTokenList,
  getUserInfo,
  updateFrpAdminRule,
} from '@/api'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()
const user = useUserStore()
const frpAdminRule = useFrpAdminRuleStore()
const frpAdminToken = useFrpAdminTokenStore()
const adminUser = useAdminUserStore()

const showModal = ref(false)
const createRule = ref(true)
const rulePortRange = ref(true)
const ruleId = ref('')
const ruleMin = ref('')
const ruleMax = ref('')
const ruleToken = ref('')
const ruleUser = ref('')

const tokenSelectOption = computed(() =>
  frpAdminToken.tokens.map((item) => {
    return {
      title: item.name,
      value: item.id,
    }
  }),
)
const userSelectOption = computed(() =>
  adminUser.users.map((item) => {
    return {
      title: `${item.username}(${item.nickname})`,
      value: item.id,
    }
  }),
)

const tokenFilter = ref('')
const userFilter = ref('')
const tokenFilterOptions = computed(() => [
  { title: '全部', value: '' },
  ...frpAdminToken.tokens.map((item) => ({ title: item.name, value: item.id })),
])
const userFilterOptions = computed(() => [
  { title: '全部', value: '' },
  ...adminUser.users.map((item) => ({
    title: `${item.username}(${item.nickname})`,
    value: item.id,
  })),
])
const filteredRules = computed(() =>
  frpAdminRule.rules.filter((row) => {
    if (tokenFilter.value !== '' && row.token !== tokenFilter.value) return false
    if (userFilter.value !== '' && row.user !== userFilter.value) return false
    return true
  })
)

const headers = [
  {
    title: 'ID',
    key: 'id',
    width: 60,
    sort: (rowA, rowB) => rowA.id - rowB.id,
  },
  {
    title: '最小端口',
    key: 'min',
    width: 100,
    sort: (rowA, rowB) => rowA.min - rowB.min,
  },
  {
    title: '最大端口',
    key: 'max',
    width: 100,
    sort: (rowA, rowB) => rowA.max - rowB.max,
  },
  {
    title: 'Token',
    key: 'token',
    width: 200,
    sort: (rowA, rowB) => rowA.token - rowB.token,
  },
  {
    title: '用户',
    key: 'user',
    width: 150,
    sort: (rowA, rowB) => rowA.user - rowB.user,
  },
  {
    title: '操作',
    key: 'action',
    width: 150,
    sortable: false,
  },
]
function openCreateModal() {
  ruleId.value = ''
  ruleMin.value = ''
  ruleMax.value = ''
  ruleToken.value = ''
  ruleUser.value = ''
  createRule.value = true
  showModal.value = true
}
function openUpdateModal(row) {
  ruleId.value = row.id
  ruleMin.value = row.min
  ruleMax.value = row.max
  rulePortRange.value = ruleMin.value !== ruleMax.value
  ruleToken.value = row.token
  ruleUser.value = row.user
  createRule.value = false
  showModal.value = true
}
async function submitModal() {
  showModal.value = false
  if (!rulePortRange.value) {
    ruleMax.value = ruleMin.value
  }
  if (createRule.value) {
    let [status, data] = await createFrpAdminRule(
      ruleMin.value,
      ruleMax.value,
      ruleToken.value,
      ruleUser.value,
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
    let [status, data] = await updateFrpAdminRule(
      ruleId.value,
      ruleMin.value,
      ruleMax.value,
      ruleToken.value,
      ruleUser.value,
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
async function deleteRule(row) {
  dialog.info({
    title: '是否删除',
    content: `是否删除端口规则？"`,
    negativeText: '取消',
    positiveText: '确定',
    async onPositiveClick() {
      let [status, data] = await deleteFrpAdminRule(row.id)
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
const dialogError = (content) => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定',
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
async function loadFrpAdminTokenList() {
  let [status, data] = await getFrpAdminTokenList()
  if (!status) {
    return dialogError(data)
  }
  frpAdminToken.tokens = data
  return true
}
async function loadFrpAdminRuleList() {
  let [status, data] = await getFrpAdminRuleList()
  if (!status) {
    return dialogError(data)
  }
  frpAdminRule.rules = data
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
async function loadDataList() {
  loadingBar.start()
  if (!(await loadUserInfo())) return
  if (!(await loadFrpAdminTokenList())) return
  if (!(await loadFrpAdminRuleList())) return
  if (!(await loadAdminUserList())) return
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
    <v-card-title class="page-title">Frp 端口规则管理（管理员）</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn size="large" color="primary" @click="openCreateModal()">创建端口规则</v-btn>
        <v-spacer />
        <v-select
          v-model="tokenFilter"
          :items="tokenFilterOptions"
          label="Token"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 200px"
        />
        <v-select
          v-model="userFilter"
          :items="userFilterOptions"
          label="用户"
          variant="outlined"
          density="compact"
          hide-details
          style="max-width: 220px"
        />
      </div>
      <v-data-table
        :headers="headers"
        :items="filteredRules"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.token="{ item }">
          {{ item.token_info?.name }}({{ item.token }})
        </template>
        <template #item.user="{ item }">
          {{ item.user_info?.nickname }}({{ item.user_info?.username }})
        </template>
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="primary" @click="openUpdateModal(item)">编辑</v-btn>
            <v-btn size="small" color="error" @click="deleteRule(item)">删除</v-btn>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>

  <v-dialog v-model="showModal" max-width="440">
    <v-card rounded="lg">
      <v-card-title class="dialog-title">{{ createRule ? '创建' : '编辑' }}端口规则</v-card-title>
      <v-card-text class="pt-4">
        <div class="d-flex flex-column ga-3">
          <v-text-field
            v-if="!createRule"
            :model-value="ruleId"
            label="ID"
            variant="outlined"
            density="comfortable"
            readonly
            disabled
          />
          <div>
            <div class="form-label">端口类型</div>
            <v-radio-group v-model="rulePortRange" inline hide-details density="compact">
              <v-radio :value="false" label="单个端口" />
              <v-radio :value="true" label="端口范围" />
            </v-radio-group>
          </div>
          <v-text-field
            v-model="ruleMin"
            type="number"
            :label="(rulePortRange ? '最小' : '') + '端口'"
            variant="outlined"
            density="comfortable"
            hide-details
          />
          <v-text-field
            v-if="rulePortRange"
            v-model="ruleMax"
            type="number"
            label="最大端口"
            variant="outlined"
            density="comfortable"
            hide-details
          />
          <v-select
            v-model="ruleToken"
            :items="tokenSelectOption"
            label="Token"
            variant="outlined"
            density="comfortable"
          />
          <v-select
            v-model="ruleUser"
            :items="userSelectOption"
            label="用户"
            variant="outlined"
            density="comfortable"
          />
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
</style>
