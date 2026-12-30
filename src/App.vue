<script setup>
import { computed, ref, watchEffect } from 'vue'
import { useTheme } from 'vuetify'
import HeaderComponent from '@/components/header-component.vue'
import MenuComponent from '@/components/menu-component.vue'
import AppFeedback from '@/components/AppFeedback.vue'
import { useThemeStore } from '@/stores/theme.js'

const theme = useThemeStore()
const vuetifyTheme = useTheme()
watchEffect(() => {
  vuetifyTheme.change(theme.dark ? 'dark' : 'light')
})

const noMenuList = ['/login', '/register', '/404']
const urlPath = ref(location.pathname)

const showMenu = computed(() => noMenuList.indexOf(urlPath.value) === -1)
setInterval(() => {
  urlPath.value = location.pathname
}, 100)
</script>

<template>
  <v-app>
    <header-component />
    <menu-component v-if="showMenu" />
    <v-main>
      <v-container fluid class="page-container">
        <RouterView />
      </v-container>
    </v-main>
    <app-feedback />
  </v-app>
</template>
