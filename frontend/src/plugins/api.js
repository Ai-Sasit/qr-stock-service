import { getInstance } from './axios'

class ApiService {
    constructor() {
        this.https = getInstance()
    }

    // Products
    getProducts() {
        return this.https.get('/api/v1/products')
    }

    getProductById(id) {
        return this.https.get(`/api/v1/products/${id}`)
    }

    createProduct(data) {
        return this.https.post('/api/v1/products', data)
    }

    deleteProduct(id) {
        return this.https.delete(`/api/v1/products/${id}`)
    }
}

export default {
    install: (app) => {
        app.config.globalProperties.$api = new ApiService()
    }
}
