import { createApp } from 'vue'
import App from './App.vue'
import AppIcon from './components/AppIcon.vue'
import router from './router'
import { initTheme } from './theme'
import './styles/public.css'

initTheme()
const app = createApp(App)
app.component('AppIcon', AppIcon)
app.use(router)
router.isReady().then(() => app.mount('#app'))
