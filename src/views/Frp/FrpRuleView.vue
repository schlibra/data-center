<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import {
  getFrpTokenList,
  createFrpRule,
  deleteFrpRule,
  getFrpRuleList,
  updateFrpRule,
  getUserInfo,
} from '@/api'
import { useFrpTokenStore, useFrpRuleStore, useUserStore } from '@/stores'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()
const user = useUserStore()
const frpToken = useFrpTokenStore()
const frpRule = useFrpRuleStore()

const showModal = ref(false)
const createRule = ref(true)
const ruleId = ref('')
const ruleMin = ref('')
const ruleMax = ref('')
const ruleToken = ref('')
const rulePortRange = ref(true)
const options = computed(() =>
  frpToken.tokens.map((item) => {
    return {
      title: item.name,
      value: item.id,
    }
  }),
)

const tokenFilter = ref('')
const tokenFilterOptions = computed(() => [
  { title: '全部', value: '' },
  ...frpToken.tokens.map((item) => ({ title: item.name, value: item.id })),
])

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
    title: '操作',
    key: 'action',
    width: 150,
    sortable: false,
  },
]

const filteredRules = computed(() =>
  frpRule.rules.filter(
    (row) => tokenFilter.value === '' || row.token === tokenFilter.value
  )
)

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
async function loadFrpTokenList() {
  let [status, data] = await getFrpTokenList()
  if (!status) {
    return dialogError(data)
  }
  frpToken.tokens = data
  return true
}

async function loadFrpRuleList() {
  let [status, data] = await getFrpRuleList()
  if (!status) {
    return dialogError(data)
  }
  frpRule.rules = data
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!(await loadUserInfo())) return
  if (!(await loadFrpTokenList())) return
  if (!(await loadFrpRuleList())) return
  loadingBar.finish()
}
async function deleteRule(row) {
  dialog.info({
    title: '是否删除',
    content: `是否删除端口规则？"`,
    negativeText: '取消',
    positiveText: '确定',
    async onPositiveClick() {
      let [status, data] = await deleteFrpRule(row.id)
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
  createRule.value = true
  ruleId.value = ''
  ruleMin.value = ''
  ruleMax.value = ''
  ruleToken.value = ''
  showModal.value = true
}
function openUpdateModal(row) {
  createRule.value = false
  ruleId.value = row.id
  ruleMin.value = row.min
  ruleMax.value = row.max
  ruleToken.value = row.token
  showModal.value = true
}
async function submitModal() {
  showModal.value = false
  if (createRule.value) {
    let [status, data] = await createFrpRule(ruleMin.value, ruleMax.value, ruleToken.value)
    if (!status) {
      return dialog.error({
        title: '创建失败',
        content: data,
        positiveText: '确定',
      })
    } else {
      message.success('创建成功')
    }
  } else {
    let [status, data] = await updateFrpRule(
      ruleId.value,
      ruleMin.value,
      ruleMax.value,
      ruleToken.value,
    )
    if (!status) {
      return dialog.error({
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
    <v-card-title class="page-title">Frp 端口规则管理</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn color="primary" size="large" @click="openCreateModal()">创建端口规则</v-btn>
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
      </div>
      <v-data-table
        :headers="headers"
        :items="filteredRules"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.token="{ item }">
          {{ item.token_info?.name }} ( {{ item.token }} )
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

  <v-dialog v-model="showModal" max-width="420">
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
            disabled
            readonly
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
            :items="options"
            label="Token"
            variant="outlined"
            density="comfortable"
            hide-details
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
