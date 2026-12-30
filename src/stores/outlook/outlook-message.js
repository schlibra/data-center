import {defineStore} from "pinia";
import {computed, ref} from "vue";

export const useOutlookMessageStore = defineStore('outlook-message', {
  state() {
    const mailRecord = ref('')
    const message = ref([])
    const count = computed(() => message.value.length)
    return {
      mailRecord,
      message,
      count
    }
  },
  persist: true
})