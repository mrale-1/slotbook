import { createApp } from 'vue'
import '@fontsource-variable/onest/wght.css'
import './style.css'
import App from './App.vue'
import DemoWebhooks from './DemoWebhooks.vue'

window.addEventListener('pageshow', event => {
  if (event.persisted) location.reload()
})
createApp(location.pathname === '/demo/webhooks' ? DemoWebhooks : App).mount('#app')
