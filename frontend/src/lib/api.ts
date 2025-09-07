import axios, { AxiosInstance, AxiosRequestConfig } from 'axios'

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'

class ApiClient {
  private client: AxiosInstance
  private authToken: string | null = null

  constructor() {
    this.client = axios.create({
      baseURL: `${API_URL}/api/v1`,
      timeout: 30000,
      headers: {
        'Content-Type': 'application/json',
      },
    })

    // Request interceptor to add auth token
    this.client.interceptors.request.use(
      (config) => {
        if (this.authToken) {
          config.headers.Authorization = `Bearer ${this.authToken}`
        }
        return config
      },
      (error) => {
        return Promise.reject(error)
      }
    )

    // Response interceptor for error handling
    this.client.interceptors.response.use(
      (response) => response,
      (error) => {
        if (error.response?.status === 401) {
          // Token might be expired, clear it
          this.removeAuthToken()
          if (typeof window !== 'undefined') {
            localStorage.removeItem('auth_token')
            // Redirect to login if not already there
            if (!window.location.pathname.includes('/auth')) {
              window.location.href = '/auth/login'
            }
          }
        }
        return Promise.reject(error)
      }
    )
  }

  setAuthToken(token: string) {
    this.authToken = token
  }

  removeAuthToken() {
    this.authToken = null
  }

  async get(url: string, config?: AxiosRequestConfig) {
    return this.client.get(url, config)
  }

  async post(url: string, data?: any, config?: AxiosRequestConfig) {
    return this.client.post(url, data, config)
  }

  async put(url: string, data?: any, config?: AxiosRequestConfig) {
    return this.client.put(url, data, config)
  }

  async patch(url: string, data?: any, config?: AxiosRequestConfig) {
    return this.client.patch(url, data, config)
  }

  async delete(url: string, config?: AxiosRequestConfig) {
    return this.client.delete(url, config)
  }
}

export const api = new ApiClient()

// Helper functions for specific API endpoints
export const authAPI = {
  login: (email: string, password: string) =>
    api.post('/auth/login', { email, password }),
  
  register: (email: string, password: string, firstName: string, lastName: string) =>
    api.post('/auth/register', {
      email,
      password,
      first_name: firstName,
      last_name: lastName,
    }),
  
  refreshToken: () => api.post('/auth/refresh'),
  
  getProfile: () => api.get('/user/profile'),
  
  updateProfile: (firstName: string, lastName: string) =>
    api.put('/user/profile', {
      first_name: firstName,
      last_name: lastName,
    }),
}

export const twitterAPI = {
  getAuthUrl: () => api.get('/twitter/auth-url'),
  
  handleCallback: (code: string, state: string) =>
    api.post('/twitter/callback', { code, state }),
  
  getAccounts: () => api.get('/twitter/accounts'),
  
  updateAccount: (accountId: number, data: any) =>
    api.put(`/twitter/accounts/${accountId}`, data),
  
  deleteAccount: (accountId: number) =>
    api.delete(`/twitter/accounts/${accountId}`),
  
  triggerSync: () => api.post('/twitter/sync'),
  
  getSyncHistory: (limit = 20, offset = 0) =>
    api.get(`/twitter/sync-history?limit=${limit}&offset=${offset}`),
}

export const billingAPI = {
  getPlans: () => api.get('/subscription/plans'),
  
  createCheckoutSession: (priceId: string) =>
    api.post('/billing/checkout', { price_id: priceId }),
  
  getCurrentSubscription: () => api.get('/billing/subscription'),
}

export const healthAPI = {
  health: () => api.get('/health'),
}