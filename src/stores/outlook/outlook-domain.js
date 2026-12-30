import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

export const useOutlookDomainStore = defineStore('outlook-domain', {
  state() {
    const domain = ref([])
    const count = computed(() => domain.value.length)
    return {
      domain, count
    }
  },
  persist: true
})