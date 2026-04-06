import router from '@/router'
import { createPinia } from 'pinia'
import PrimeVue from 'primevue/config'
import Tooltip from 'primevue/tooltip'
import Aura from '@primeuix/themes/aura'
import toast from './toast'
import alert from './alert'
import Toast from 'primevue/toast'
import ConfirmDialog from 'primevue/confirmdialog'
import api from './api'
import globalStore from '@/stores/global'
import 'primeicons/primeicons.css'

export default function registerPlugins(app) {
    const pinia = createPinia()

    app.component('Toast', Toast)
    app.component('ConfirmDialog', ConfirmDialog)

    app.use(PrimeVue, {
        theme: {
            preset: Aura,
            options: {
                prefix: 'p',
                darkModeSelector: '.dark',
                cssLayer: false
            }
        }
    })
    app.use(router)
    app.use(pinia)
    app.use(globalStore)
    app.use(api)
    app.use(toast)
    app.use(alert)
    app.directive('tooltip', Tooltip)
}
