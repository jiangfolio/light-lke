import { createPinia } from 'pinia'
import { createApp } from 'vue'

import App from './App.vue'
import router from './router'

import 'antdv-next/dist/reset.css'
import '@antdv-next/x-markdown/themes/index.css'
import '@antdv-next/x-markdown/themes/light.css'
import './style.css'
// @antdv-next/x 组件样式随 antdv-next 主题；如需可再补 X 专属 css

if (import.meta.env.VITE_APP_TITLE) {
  document.title = import.meta.env.VITE_APP_TITLE
}

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.mount('#app')
