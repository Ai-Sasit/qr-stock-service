import ToastService from 'primevue/toastservice'
import { useToast } from 'primevue/usetoast'

class Toastify {
    toast = null

    initialize() {
        console.info('[PrimeVue] Toastify initialized 🌿')
        this.toast = useToast()
    }

    success(title, message, position = 'br') {
        this.toast.add({
            severity: 'success',
            summary: title,
            detail: message,
            life: 3000,
            group: position
        })
    }

    error(title, message, position = 'br') {
        this.toast.add({
            severity: 'error',
            summary: title,
            detail: message,
            life: 5000,
            group: position
        })
    }

    warning(title, message, position = 'br') {
        this.toast.add({
            severity: 'warn',
            summary: title,
            detail: message,
            life: 4000,
            group: position
        })
    }

    info(title, message, position = 'br') {
        this.toast.add({
            severity: 'info',
            summary: title,
            detail: message,
            life: 3000,
            group: position
        })
    }

    alert(severity, message) {
        this.toast.add({
            severity: severity,
            summary: message,
            life: 3000,
            group: 'tc'
        })
    }
}

export const useToastify = () => {
    const toastify = new Toastify()

    return {
        initialize: toastify.initialize.bind(toastify),
        showSuccess: toastify.success.bind(toastify),
        showError: toastify.error.bind(toastify),
        showWarning: toastify.warning.bind(toastify),
        showInfo: toastify.info.bind(toastify)
    }
}

export default {
    install: (app) => {
        app.use(ToastService)
        app.config.globalProperties.$toastify = new Toastify()
    }
}
