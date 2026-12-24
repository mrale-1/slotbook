import { createApp } from 'vue'
import '@fontsource-variable/onest/wght.css'
import './style.css'
import App from './App.vue'

window.addEventListener('pageshow', event => {
  if (event.persisted) location.reload()
})
createApp(App).mount('#app')
