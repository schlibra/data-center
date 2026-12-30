import { createApp } from 'vue'
import { createPinia } from 'pinia'
import piniaPluginPersistedstate from 'pinia-plugin-persistedstate'
import 'vuetify/styles'
import '@mdi/font/css/materialdesignicons.css'
import './styles/app.css'

import { createVuetify } from 'vuetify'
import { zhHans } from 'vuetify/locale'

import App from './App.vue'
import router from './router'

const app = createApp(App)
const pinia = createPinia()
pinia.use(piniaPluginPersistedstate)
app.use(pinia)
app.use(router)
app.use(
  createVuetify({
    locale: {
      locale: 'zhHans',
      messages: { zhHans },
    },
    theme: {
      defaultTheme: 'dark',
    },
  }),
)

app.mount('#app')
