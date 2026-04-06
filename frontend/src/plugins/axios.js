import axios from 'axios'

export const getInstance = () => {
    const instance = axios.create({
        baseURL: import.meta.env.VITE_API_BASE_URL
    })

    instance.interceptors.request.use(
        (config) => {
            const token = sessionStorage.getItem('token')

            if (token) {
                config.headers.Authorization = `Bearer ${token}`
            }

            config.headers['Accept-Language'] = localStorage.getItem('lang') ?? 'en'
            return config
        },
        (error) => {
            Promise.reject(error)
        }
    )

    return instance
}
