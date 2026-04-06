import ConfirmationService from 'primevue/confirmationservice'
import { useConfirm } from 'primevue/useconfirm'

class Alert {
    confirm = null

    initialize() {
        console.info('[PrimeVue] Alert initialized 🚨')
        this.confirm = useConfirm()
    }

    async info(title, msg) {
        this.confirm.require({
            message: msg,
            header: title,
            icon: 'pi pi-info-circle',
            acceptClass: 'p-button-info'
        })
    }

    async warn(title, msg) {
        return new Promise((resolve, reject) => {
            this.confirm.require({
                message: msg,
                header: title,
                icon: 'pi pi-exclamation-circle',
                acceptClass: 'p-button-warn',
                rejectClass: 'p-button-info p-button-text',
                acceptLabel: 'ยืนยัน',
                rejectLabel: 'ยกเลิก',
                accept: () => resolve(true),
                reject: () => resolve(false)
            })
        })
    }

    async delete(title, msg) {
        return new Promise((resolve, reject) => {
            this.confirm.require({
                message: msg,
                header: title,
                icon: 'pi pi-times-circle',
                acceptClass: 'p-button-danger',
                rejectClass: 'p-button-info p-button-text',
                acceptLabel: 'ยืนยัน',
                rejectLabel: 'ยกเลิก',
                accept: () => resolve(true),
                reject: () => resolve(false)
            })
        })
    }
}

export default {
    install: (app) => {
        app.use(ConfirmationService)
        app.config.globalProperties.$alert = new Alert()
    }
}
