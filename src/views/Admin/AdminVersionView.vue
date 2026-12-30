<script setup>
import { onMounted, onUnmounted } from 'vue'
import { useDialog, useLoadingBar, useMessage } from '@/utils/feedback.js'
import { useAdminVersionStore, useUserStore } from '@/stores/index.js'
import { getAdminVersion, getUserInfo, upgradeAdminVersion } from '@/api/index.js'
import { event } from '@/utils/event.js'

const dialog = useDialog()
const message = useMessage()
const loadingBar = useLoadingBar()
const user = useUserStore()
const adminVersion = useAdminVersionStore()

const dialogError = content => {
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

async function loadAdminVersion() {
  let [status, data] = await getAdminVersion()
  if (!status) {
    return dialogError(data)
  }
  adminVersion.set(data)
  return true
}

async function loadDataList() {
  loadingBar.start()
  if (!await loadUserInfo()) return
  if (!await loadAdminVersion()) return
  loadingBar.finish()
}
async function doUpgrade() {
  let [status, data] = await upgradeAdminVersion()
  if (!status) {
    dialog.error({
      title: '版本更新失败',
      content: data,
      positiveText: '确定',
    })
  } else {
    message.success('版本更新成功')
  }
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
    <v-card-title class="page-title">管理员 版本管理</v-card-title>
    <v-card-text class="pt-4">
      <v-table density="comfortable" class="version-table">
        <tbody>
          <tr>
            <th>版本号</th>
            <td>{{ adminVersion.version }}</td>
          </tr>
          <tr>
            <th>提交Hash</th>
            <td>{{ adminVersion.commit }}</td>
          </tr>
          <tr>
            <th>构建时间</th>
            <td>{{ adminVersion.buildTime }}</td>
          </tr>
          <tr>
            <th>最新版本</th>
            <td>
              <span :class="adminVersion.version === adminVersion.latestVersion ? '' : 'text-success'">
                {{ adminVersion.latestVersion }}
              </span>
            </td>
          </tr>
        </tbody>
      </v-table>
    </v-card-text>
    <v-card-actions class="px-4 pb-4">
      <v-btn size="large" color="warning" @click="doUpgrade()">更新版本</v-btn>
    </v-card-actions>
  </v-card>
</template>

<style scoped>
.version-table {
  max-width: 720px;
}

.version-table th {
  width: 160px;
  font-weight: 500;
}
</style>
