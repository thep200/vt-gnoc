import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router'
import './styles.css'

const app = createApp(App).use(router)
// Before the first navigation the route has no meta, so the signed-in shell would show and call the API.
router.isReady().then(() => app.mount('#app'))
