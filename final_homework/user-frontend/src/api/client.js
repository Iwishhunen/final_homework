import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 120000,
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('user_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      const isAuthPage = window.location.pathname.includes('/login') || window.location.pathname.includes('/register')
      if (!isAuthPage) {
        localStorage.removeItem('user_token')
        localStorage.removeItem('user_role')
        localStorage.removeItem('user_user_id')
        localStorage.removeItem('user_username')
        window.location.href = '/user/login'
      }
    }
    return Promise.reject(err)
  }
)

export default api
