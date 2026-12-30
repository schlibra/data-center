<script setup>
import { createOpenVPNGroup, deleteOpenVPNGroup, getOpenVPNGroupList, getUserInfo, updateOpenVPNGroup } from '@/api/index.js'
import { useOpenVPNGroupStore, useUserStore } from '@/stores/index.js'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { onMounted, onUnmounted, ref } from 'vue'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()

const user = useUserStore()
const openVPNGroup = useOpenVPNGroupStore()

const showModal = ref(false)
const createGroup = ref(true)
const groupId = ref('')
const groupName = ref('')
const groupRule = ref([])

const headers = [
  {
    title: 'ID',
    key: 'id',
    width: 50,
    sortable: false,
  },
  {
    title: 'IP组名称',
    key: 'group_name',
    width: 100,
    sortable: false,
  },
  {
    title: '引用次数',
    key: 'ref_count',
    width: 100,
    sortable: false,
  },
  {
    title: 'IP规则',
    key: 'group_value',
    width: 250,
    sortable: false,
  },
  {
    title: '操作',
    key: 'action',
    width: 200,
    sortable: false,
  },
]

function groupIPs(row) {
  return (row.group_value || [])
    .map((item) => {
      return item.ip
    })
    .join(', ')
}

const dialogError = (content) => {
  dialog.error({
    title: '数据获取失败',
    content,
    positiveText: '确定',
  })
}
function openCreateModal() {
  createGroup.value = true
  groupId.value = ''
  groupName.value = ''
  groupRule.value = []
  showModal.value = true
}
function openUpdateModal(row) {
  createGroup.value = false
  groupId.value = row.id
  groupName.value = row.group_name
  groupRule.value = row.group_value.map((item) => {
    return item.ip
  })
  showModal.value = true
}
async function submitModal() {
  showModal.value = false
  if (createGroup.value) {
    let [status, data] = await createOpenVPNGroup(
      groupName.value,
      groupRule.value.map((item) => {
        return { ip: item }
      }),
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
    let [status, data] = await updateOpenVPNGroup(groupId.value, groupName.value, groupRule.value.map((item) => {
      return { ip: item }
    }))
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
function deleteGroup(row) {
  dialog.info({
    title: '是否删除',
    content: `是否删除IP组"${row.group_name}"？`,
    positiveText: '确定',
    negativeText: '取消',
    async onPositiveClick() {
      let [status, data] = await deleteOpenVPNGroup(row.id)
      if (!status) {
        dialog.error({
          title: '删除失败',
          content: data,
          positiveText: '确定',
        })
      } else {
        message.success('删除成功')
      }
      await loadDataList()
    }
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
async function loadOpenVPNGroupList() {
  let [status, data] = await getOpenVPNGroupList()
  if (!status) {
    return dialogError(data)
  }
  openVPNGroup.groups = data.ip_data
  return true
}
async function loadDataList() {
  loadingBar.start()
  if (!(await loadUserInfo())) return
  if (!(await loadOpenVPNGroupList())) return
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
    <v-card-title class="page-title">OpenVPN IP组管理</v-card-title>
    <v-card-text class="pt-4">
      <div class="page-card-toolbar">
        <v-btn size="large" color="primary" @click="openCreateModal()">创建IP组</v-btn>
      </div>
      <v-data-table
        :headers="headers"
        :items="openVPNGroup.groups"
        item-value="id"
        density="compact"
        hover
      >
        <template #item.group_value="{ item }">
          {{ groupIPs(item) }}
        </template>
        <template #item.action="{ item }">
          <div class="d-flex ga-2">
            <v-btn size="small" color="primary" @click="openUpdateModal(item)">编辑</v-btn>
            <v-btn size="small" color="error" @click="deleteGroup(item)">删除</v-btn>
          </div>
        </template>
      </v-data-table>
    </v-card-text>
  </v-card>

  <v-dialog v-model="showModal" max-width="440">
    <v-card rounded="lg">
      <v-card-title class="dialog-title">{{ createGroup ? '创建' : '编辑' }}IP组</v-card-title>
      <v-card-text class="pt-4">
        <div class="d-flex flex-column ga-3">
          <v-text-field
            v-if="!createGroup"
            :model-value="groupId"
            label="ID"
            variant="outlined"
            density="comfortable"
            disabled
            readonly
          />
          <v-text-field
            v-model="groupName"
            label="IP组名称"
            variant="outlined"
            density="comfortable"
          />
          <div>
            <div class="form-label">IP规则</div>
            <div class="d-flex flex-column ga-2">
              <div v-for="(item, index) in groupRule" :key="index" class="d-flex ga-2 align-center">
                <v-text-field
                  v-model="groupRule[index]"
                  variant="outlined"
                  density="compact"
                  hide-details
                />
                <v-btn
                  icon="mdi-delete-outline"
                  variant="text"
                  color="error"
                  size="small"
                  @click="groupRule.splice(index, 1)"
                />
              </div>
              <div>
                <v-btn
                  variant="tonal"
                  color="primary"
                  prepend-icon="mdi-plus"
                  @click="groupRule.push('')"
                >
                  添加
                </v-btn>
              </div>
            </div>
          </div>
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
