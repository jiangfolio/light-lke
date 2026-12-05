import { createPinia } from 'pinia'
import { createApp } from 'vue'

import App from './App.vue'
import router from './router'

import 'antdv-next/dist/reset.css'
import '@comark/plugin-katex/katex.css'
import './style.css'

if (import.meta.env.VITE_APP_TITLE) {
  document.title = import.meta.env.VITE_APP_TITLE
}

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.mount('#app')
