import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { User, TokenPair } from '@/types'
import { authAPI, userAPI } from '@/api'
import router from '@/router'
import { generateECDHKeyPair, generateSigningKeyPair, exportPublicKey, exportPrivateKey } from '@/utils/crypto'
import { clearSessionKeys } from '@/utils/e2ee'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const accessToken = ref<string>(localStorage.getItem('access_token') || '')
  const refreshToken = ref<string>(localStorage.getItem('refresh_token') || '')
  const isAuthenticated = computed(() => !!accessToken.value && !!user.value)

  // 页面刷新时立即从 localStorage 恢复用户信息，避免竞态
  function restoreSession() {
    const stored = localStorage.getItem('user')
    if (stored) {
      try {
        user.value = JSON.parse(stored)
      } catch {
        // ignore
      }
    }
  }
  restoreSession()

  async function login(username: string, password: string) {
    const response = await authAPI.login({ username, password })
    const data = response.data.data
    if (data) {
      user.value = data.user
      accessToken.value = data.token_pair.access_token
      refreshToken.value = data.token_pair.refresh_token
      localStorage.setItem('access_token', data.token_pair.access_token)
      localStorage.setItem('refresh_token', data.token_pair.refresh_token)
      localStorage.setItem('user', JSON.stringify(data.user))
      // 登录后确保本地有密钥（换设备登录时自动生成并更新到服务器）
      await ensureKeys()
    }
  }

  async function register(data: {
    username: string
    email: string
    password: string
    public_key: string
    sign_key: string
  }) {
    const response = await authAPI.register(data)
    const respData = response.data.data
    if (respData) {
      user.value = respData.user
      accessToken.value = respData.token_pair.access_token
      refreshToken.value = respData.token_pair.refresh_token
      localStorage.setItem('access_token', respData.token_pair.access_token)
      localStorage.setItem('refresh_token', respData.token_pair.refresh_token)
      localStorage.setItem('user', JSON.stringify(respData.user))
    }
  }

  async function logout() {
    try {
      await authAPI.logout()
    } finally {
      user.value = null
      accessToken.value = ''
      refreshToken.value = ''
      localStorage.removeItem('access_token')
      localStorage.removeItem('refresh_token')
      localStorage.removeItem('user')
      router.push('/login')
    }
  }

  async function fetchProfile() {
    try {
      const response = await userAPI.getProfile()
      user.value = response.data.data as User
      // 确保本地有密钥（页面刷新后恢复会话时）
      await ensureKeys()
    } catch {
      logout()
    }
  }

  // 确保本地有加密密钥，如果没有则自动生成并同步到服务器
  async function ensureKeys() {
    const hasEncKey = !!localStorage.getItem('enc_private_key')
    const hasSignKey = !!localStorage.getItem('sign_private_key')
    if (hasEncKey && hasSignKey) return

    try {
      const encKeyPair = await generateECDHKeyPair()
      const signKeyPair = await generateSigningKeyPair()
      const encPrivateJWK = await exportPrivateKey(encKeyPair.privateKey)
      const signPrivateJWK = await exportPrivateKey(signKeyPair.privateKey)
      localStorage.setItem('enc_private_key', JSON.stringify(encPrivateJWK))
      localStorage.setItem('sign_private_key', JSON.stringify(signPrivateJWK))

      const encPubJWK = await exportPublicKey(encKeyPair.publicKey)
      const signPubJWK = await exportPublicKey(signKeyPair.publicKey)
      const encPubStr = JSON.stringify(encPubJWK)
      const signPubStr = JSON.stringify(signPubJWK)

      await userAPI.updateKeys(encPubStr, signPubStr)

      // 更新本地缓存的 user 对象中的公钥
      if (user.value) {
        user.value = { ...user.value, public_key: encPubStr, sign_key: signPubStr }
        localStorage.setItem('user', JSON.stringify(user.value))
      }

      // 清除 E2EE 模块中缓存的旧密钥及所有派生会话密钥，
      // 强制后续加密/解密使用新生成的密钥对
      clearSessionKeys()
    } catch (e) {
      console.error('Failed to ensure encryption keys:', e)
    }
  }

  return {
    user,
    accessToken,
    refreshToken,
    isAuthenticated,
    login,
    register,
    logout,
    fetchProfile,
    restoreSession,
    ensureKeys,
  }
})
