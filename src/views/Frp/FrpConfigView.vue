<script setup>
import { useFrpConfigStore } from '@/stores'
import { ref } from 'vue'

const configRef = ref(null)

const copyConfig = () => {
  const el = configRef.value?.$el?.querySelector('textarea')
  if (!el) return
  el.focus()
  el.select()
  document.execCommand('copy')
}

const frpConfig = useFrpConfigStore()
const selectOptions = [
  {
    label: 'TCP',
    value: 'tcp',
  },
  {
    label: 'UDP',
    value: 'udp',
  }
]
function onCreate() {
  return {
    name: '',
    type: '',
    localIP: '',
    localPort: '',
    remotePort: '',
  }
}
function addConfig() {
  frpConfig.mainConfig.push(onCreate())
}
function removeConfig(index) {
  frpConfig.mainConfig.splice(index, 1)
}
</script>

<template>
  <v-card rounded="lg" elevation="2">
    <v-card-title class="page-title">配置生成</v-card-title>
    <v-card-text class="pt-5">
      <div class="d-flex flex-column ga-5">
        <div>
          <div class="form-label">前置配置</div>
          <v-textarea
            v-model="frpConfig.preConfig"
            rows="2"
            variant="outlined"
            hide-details
          />
        </div>

        <div>
          <div class="form-label">映射配置</div>
          <div class="d-flex flex-column ga-2">
            <v-card
              v-for="(item, index) in frpConfig.mainConfig"
              :key="index"
              variant="outlined"
              rounded="lg"
              class="pa-3"
            >
              <div class="d-flex flex-wrap align-center ga-2">
                <v-text-field
                  v-model="item.name"
                  placeholder="名称"
                  variant="outlined"
                  density="compact"
                  hide-details
                  style="max-width: 150px"
                />
                <v-text-field
                  v-model="item.localIP"
                  placeholder="本地IP"
                  variant="outlined"
                  density="compact"
                  hide-details
                  style="max-width: 150px"
                />
                <v-select
                  v-model="item.type"
                  :items="selectOptions"
                  item-title="label"
                  item-value="value"
                  placeholder="映射类型"
                  variant="outlined"
                  density="compact"
                  hide-details
                  style="max-width: 150px"
                />
                <v-text-field
                  v-model="item.localPort"
                  type="number"
                  placeholder="本地端口"
                  variant="outlined"
                  density="compact"
                  hide-details
                  style="max-width: 150px"
                />
                <v-text-field
                  v-model="item.remotePort"
                  type="number"
                  placeholder="远程端口"
                  variant="outlined"
                  density="compact"
                  hide-details
                  style="max-width: 150px"
                />
                <v-btn
                  icon="mdi-delete-outline"
                  variant="text"
                  color="error"
                  size="small"
                  @click="removeConfig(index)"
                />
              </div>
            </v-card>
            <div>
              <v-btn color="primary" variant="tonal" prepend-icon="mdi-plus" @click="addConfig()">
                创建映射配置
              </v-btn>
            </div>
          </div>
        </div>

        <div>
          <div class="form-label">完整配置</div>
          <v-textarea
            ref="configRef"
            :model-value="frpConfig.resultConfig"
            rows="8"
            variant="outlined"
            hide-details
            class="mono"
          />
        </div>
      </div>
    </v-card-text>
    <v-card-actions class="justify-center pb-5 ga-3">
      <v-btn color="warning" size="large" @click="frpConfig.clear()">清空</v-btn>
      <v-btn color="primary" size="large" @click="copyConfig()">复制</v-btn>
    </v-card-actions>
  </v-card>
</template>
