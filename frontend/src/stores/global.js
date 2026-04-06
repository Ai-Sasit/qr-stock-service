import { defineStore } from 'pinia'

const globalStore = defineStore('global', {
    state: () => ({
        isLoading: true,
        breadcrumbList: []
    }),
    actions: {
        screenLoading(isLoading) {
            this.isLoading = isLoading
        },
        setBreadcrumbList(breadcrumbList) {
            this.breadcrumbList = breadcrumbList
        }
    }
})

export default {
    install(app) {
        app.config.globalProperties.$store = globalStore()
    }
}
