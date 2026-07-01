import axios, { type AxiosInstance, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import type { APIResponse, TokenPair } from '@/types'

const http: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api/v1',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 请求拦截器 - 自动附加 Access Token
http.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = localStorage.getItem('access_token')
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`
    }
    const requestId = generateRequestId()
    if (config.headers) {
      config.headers['X-Request-ID'] = requestId
    }
    return config
  },
  (error) => Promise.reject(error)
)

// 响应拦截器 - 自动刷新Token
let isRefreshing = false
let failedQueue: Array<{ resolve: Function; reject: Function }> = []

const processQueue = (error: any, token: string | null = null) => {
  failedQueue.forEach((prom) => {
    if (error) {
      prom.reject(error)
    } else {
      prom.resolve(token)
    }
  })
  failedQueue = []
}

http.interceptors.response.use(
  (response: AxiosResponse<APIResponse>) => {
    return response
  },
  async (error) => {
    const originalRequest = error.config

    // Token过期，尝试刷新
    if (error.response?.status === 401 && !originalRequest._retry) {
      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          failedQueue.push({ resolve, reject })
        })
          .then((token) => {
            originalRequest.headers.Authorization = `Bearer ${token}`
            return http(originalRequest)
          })
          .catch((err) => Promise.reject(err))
      }

      originalRequest._retry = true
      isRefreshing = true

      const refreshToken = localStorage.getItem('refresh_token')
      if (!refreshToken) {
        clearAuth()
        window.location.href = '/login'
        return Promise.reject(error)
      }

      try {
        const response = await axios.post<APIResponse<TokenPair>>(
          `${import.meta.env.VITE_API_BASE_URL || '/api/v1'}/auth/refresh`,
          { refresh_token: refreshToken }
        )

        const tokenPair = response.data.data
        if (tokenPair) {
          localStorage.setItem('access_token', tokenPair.access_token)
          localStorage.setItem('refresh_token', tokenPair.refresh_token)
          originalRequest.headers.Authorization = `Bearer ${tokenPair.access_token}`
          processQueue(null, tokenPair.access_token)
          return http(originalRequest)
        }
      } catch (refreshError) {
        processQueue(refreshError, null)
        clearAuth()
        window.location.href = '/login'
        return Promise.reject(refreshError)
      } finally {
        isRefreshing = false
      }
    }

    return Promise.reject(error)
  }
)

function clearAuth() {
  localStorage.removeItem('access_token')
  localStorage.removeItem('refresh_token')
  localStorage.removeItem('user')
}

function generateRequestId(): string {
  return Date.now().toString(36) + '-' + Math.random().toString(36).substring(2, 10)
}

// API 方法

// Auth
export const authAPI = {
  register: (data: any) => http.post<APIResponse>('/auth/register', data),
  login: (data: { username: string; password: string }) =>
    http.post<APIResponse<{ user: any; token_pair: TokenPair }>>('/auth/login', data),
  refresh: (refreshToken: string) =>
    http.post<APIResponse<TokenPair>>('/auth/refresh', { refresh_token: refreshToken }),
  logout: () => http.post<APIResponse>('/auth/logout'),
}

// User
export const userAPI = {
  getProfile: () => http.get<APIResponse>('/user/profile'),
  getUser: (id: string) => http.get<APIResponse>(`/user/${id}`),
  searchUsers: (query: string, page = 1, size = 20) =>
    http.get<APIResponse>(`/user/search`, { params: { q: query, page, size } }),
  getDevices: () => http.get<APIResponse>('/user/devices'),
  revokeDevice: (id: string) => http.delete<APIResponse>(`/user/devices/${id}`),
  updateKeys: (publicKey: string, signKey: string) =>
    http.put<APIResponse>('/user/keys', { public_key: publicKey, sign_key: signKey }),
}

// Friends
export const friendsAPI = {
  getFriends: () => http.get<APIResponse>('/friends'),
  getPendingRequests: () => http.get<APIResponse>('/friends/pending'),
  sendRequest: (friendId: string) => http.post<APIResponse>('/friends/request', { friend_id: friendId }),
  acceptRequest: (friendId: string) => http.post<APIResponse>('/friends/accept', { friend_id: friendId }),
  rejectRequest: (friendId: string) => http.post<APIResponse>('/friends/reject', { friend_id: friendId }),
  removeFriend: (id: string) => http.delete<APIResponse>(`/friends/${id}`),
}

// Groups
export const groupsAPI = {
  createGroup: (data: { name: string; description?: string; max_members?: number }) =>
    http.post<APIResponse>('/groups', data),
  getGroups: () => http.get<APIResponse>('/groups'),
  getMembers: (id: string) => http.get<APIResponse>(`/groups/${id}/members`),
  addMember: (id: string, userId: string, role = 'member') =>
    http.post<APIResponse>(`/groups/${id}/members`, { user_id: userId, role }),
  removeMember: (id: string, userId: string) =>
    http.delete<APIResponse>(`/groups/${id}/members/${userId}`),
}

// Messages
export const messagesAPI = {
  getOfflineMessages: (limit = 100) =>
    http.get<APIResponse>('/messages/offline', { params: { limit } }),
  markDelivered: (messageIds: string[]) =>
    http.post<APIResponse>('/messages/delivered', { message_ids: messageIds }),
}

// Files
export const filesAPI = {
  initUpload: (data: any) => http.post<APIResponse>('/files/upload/init', data),
  uploadChunk: (id: string, chunk: number, data: Blob, hash: string) =>
    http.post<APIResponse>(`/files/upload/${id}/chunk/${chunk}`, data, {
      headers: { 'Content-Type': 'application/octet-stream', 'X-Chunk-Hash': hash },
    }),
  completeUpload: (id: string) => http.post<APIResponse>(`/files/upload/${id}/complete`),
  getFileInfo: (id: string) => http.get<APIResponse>(`/files/${id}`),
  getFiles: (page = 1, size = 20) => http.get<APIResponse>('/files', { params: { page, size } }),
  // 下载单个分块（返回 ArrayBuffer）
  downloadChunk: (id: string, chunk: number) =>
    http.get<ArrayBuffer>(`/files/${id}/chunk/${chunk}`, { responseType: 'arraybuffer' }),
  // 下载完整文件（明文，需要解密）
  async downloadFile(id: string, fileName: string, totalChunks: number) {
    const chunks: ArrayBuffer[] = []
    for (let i = 0; i < totalChunks; i++) {
      const resp = await this.downloadChunk(id, i)
      chunks.push(resp.data)
    }
    // 拼接密文
    const totalLength = chunks.reduce((sum, c) => sum + c.byteLength, 0)
    const merged = new Uint8Array(totalLength)
    let offset = 0
    for (const c of chunks) {
      merged.set(new Uint8Array(c), offset)
      offset += c.byteLength
    }
    return merged.buffer as ArrayBuffer
  },
  // 触发浏览器下载
  triggerDownload(data: ArrayBuffer, fileName: string) {
    const blob = new Blob([data], { type: 'application/octet-stream' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = fileName
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  },
}

// Audit
export const auditAPI = {
  getLogs: (params: { page?: number; size?: number; action?: string; user_id?: string }) =>
    http.get<APIResponse>('/audit/logs', { params }),
  getSecurityEvents: (page = 1, size = 20) =>
    http.get<APIResponse>('/audit/security-events', { params: { page, size } }),
}

export default http
