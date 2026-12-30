<script setup>
import { computed } from 'vue'
import {
  currentMessage,
  closeMessage,
  dialogState,
  dialogPositive,
  dialogNegative,
  dialogClose,
  loadingState,
} from '@/utils/feedback.js'

const messageColor = computed(() => {
  if (!currentMessage.value) return undefined
  return {
    success: 'success',
    error: 'error',
    warning: 'warning',
    info: 'info',
  }[currentMessage.value.type]
})

const dialogMeta = computed(() => {
  return (
    {
      success: { icon: 'mdi-check-circle', color: 'success' },
      error: { icon: 'mdi-close-circle', color: 'error' },
      warning: { icon: 'mdi-alert-circle', color: 'warning' },
      info: { icon: 'mdi-information', color: 'info' },
    }[dialogState.type] || { icon: 'mdi-information', color: 'info' }
  )
})

function onDialogToggle(value) {
  if (!value) dialogClose()
}
</script>

<template>
  <v-progress-linear
    v-if="loadingState.active"
    indeterminate
    color="primary"
    height="3"
    class="app-loading-bar"
  />
  <v-progress-linear
    v-else-if="loadingState.error"
    :model-value="100"
    color="error"
    height="3"
    class="app-loading-bar"
  />

  <v-snackbar
    :model-value="!!currentMessage"
    :timeout="-1"
    :color="messageColor"
    location="top"
    @update:model-value="(v) => { if (!v) closeMessage() }"
  >
    {{ currentMessage?.text }}
    <template #actions>
      <v-btn variant="text" size="small" @click="closeMessage">关闭</v-btn>
    </template>
  </v-snackbar>

  <v-dialog
    v-model="dialogState.show"
    max-width="480"
    :persistent="dialogState.loading"
    @update:model-value="onDialogToggle"
  >
    <v-card rounded="lg">
      <v-card-title class="dialog-title">{{ dialogState.title }}</v-card-title>
      <v-card-text class="d-flex align-start ga-3 pt-2">
        <v-icon :icon="dialogMeta.icon" :color="dialogMeta.color" size="28" />
        <div class="dialog-content">{{ dialogState.content }}</div>
      </v-card-text>
      <v-card-actions class="pa-4 pt-0 justify-end">
        <v-btn v-if="dialogState.negativeText" variant="text" @click="dialogNegative">
          {{ dialogState.negativeText }}
        </v-btn>
        <v-btn
          v-if="dialogState.positiveText"
          :color="dialogState.positiveColor"
          variant="flat"
          :loading="dialogState.loading"
          @click="dialogPositive"
        >
          {{ dialogState.positiveText }}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<style scoped>
.dialog-title {
  font-size: 1.05rem;
  font-weight: 600;
  padding: 20px 24px 0;
}
</style>
