import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { User, Group, WSMessage, OfflineMessage } from '@/types'
import { friendsAPI, groupsAPI, messagesAPI } from '@/api'
import { useAuthStore } from './auth'

const MESSAGES_STORAGE_PREFIX = 'chat_messages_'
const STORAGE_FORMAT_VERSION = 2 // 递增以清理旧格式数据

function loadMessagesFromStorage(): Map<string, WSMessage[]> {
  try {
    // 版本迁移：如果存储格式版本落后，清理旧数据
    const storedVersion = localStorage.getItem('chat_storage_version')
    if (!storedVersion || parseInt(storedVersion) < STORAGE_FORMAT_VERSION) {
      // 清除所有旧格式的聊天消息
      const keysToRemove: string[] = []
      for (let i = 0; i < localStorage.length; i++) {
        const key = localStorage.key(i)
        if (key?.startsWith(MESSAGES_STORAGE_PREFIX)) {
          keysToRemove.push(key)
        }
      }
      keysToRemove.forEach(k => localStorage.removeItem(k))
      localStorage.setItem('chat_storage_version', String(STORAGE_FORMAT_VERSION))
      return new Map()
    }

    const map = new Map<string, WSMessage[]>()
    for (let i = 0; i < localStorage.length; i++) {
      const key = localStorage.key(i)
      if (key?.startsWith(MESSAGES_STORAGE_PREFIX)) {
        const chatKey = key.slice(MESSAGES_STORAGE_PREFIX.length)
        const data = JSON.parse(localStorage.getItem(key) || '[]')
        map.set(chatKey, data)
      }
    }
    return map
  } catch {
    return new Map()
  }
}

function persistChatMessages(chatKey: string, msgs: WSMessage[]) {
  try {
    // 每个会话最多保留 200 条消息，避免 localStorage 过大
    const trimmed = msgs.length > 200 ? msgs.slice(-200) : msgs
    localStorage.setItem(MESSAGES_STORAGE_PREFIX + chatKey, JSON.stringify(trimmed))
  } catch {
    // localStorage 满了，清理旧数据
    console.warn('localStorage full, clearing old messages')
  }
}

export const useChatStore = defineStore('chat', () => {
  const friends = ref<User[]>([])
  const pendingRequests = ref<User[]>([])
  const groups = ref<Group[]>([])
  const onlineUsers = ref<Set<string>>(new Set())
  const activeChat = ref<{ type: 'user' | 'group'; id: string } | null>(null)
  const messages = ref<Map<string, WSMessage[]>>(loadMessagesFromStorage())
  const wsConnected = ref(false)

  const authStore = useAuthStore()

  // 好友
  async function fetchFriends() {
    const response = await friendsAPI.getFriends()
    friends.value = (response.data.data as User[]) || []
  }

  async function fetchPendingRequests() {
    const response = await friendsAPI.getPendingRequests()
    pendingRequests.value = (response.data.data as User[]) || []
  }

  async function sendFriendRequest(friendId: string) {
    await friendsAPI.sendRequest(friendId)
  }

  async function acceptFriendRequest(friendId: string) {
    await friendsAPI.acceptRequest(friendId)
    await fetchFriends()
    await fetchPendingRequests()
  }

  async function rejectFriendRequest(friendId: string) {
    await friendsAPI.rejectRequest(friendId)
    await fetchPendingRequests()
  }

  async function removeFriend(friendId: string) {
    await friendsAPI.removeFriend(friendId)
    await fetchFriends()
  }

  // 群组
  async function fetchGroups() {
    const response = await groupsAPI.getGroups()
    groups.value = (response.data.data as Group[]) || []
  }

  async function createGroup(name: string, description: string, maxMembers?: number) {
    await groupsAPI.createGroup({ name, description, max_members: maxMembers })
    await fetchGroups()
  }

  // 离线消息
  async function fetchOfflineMessages() {
    try {
      const response = await messagesAPI.getOfflineMessages(100)
      const offlineMsgs = (response.data.data as OfflineMessage[]) || []
      // 离线消息是密文，需要在前端解密
      // 此处在E2EE模块中处理
      const deliveredIds: string[] = []
      for (const msg of offlineMsgs) {
        deliveredIds.push(msg.id)
        // 将离线消息转换为 WSMessage 格式并存储
        const chatKey = getChatKey('user', msg.sender_id)

        // 服务端将加密 payload（含 ciphertext/iv/nonce/signature）以 base64 JSON
        // 形式存入 ciphertext 字段；前端需解码并解析出各字段用于后续解密。
        // 兼容两种格式：
        //   新格式（修复后）: {"ciphertext":"...", "iv":"...", "nonce":"...", "signature":"..."}
        //   旧格式（修复前）: {"type":"chat_message", ..., "payload":{新格式}, ...}
        let payload: any = {}
        if (msg.ciphertext) {
          try {
            const ciphertextStr = typeof msg.ciphertext === 'string'
              ? msg.ciphertext
              : String.fromCharCode(...(msg.ciphertext as unknown as number[]))
            const jsonStr = atob(ciphertextStr)
            const parsed = JSON.parse(jsonStr)
            // 检测：如果有 type 和 payload 字段 → 旧格式的完整 WSMessage
            if (parsed.payload && parsed.type) {
              payload = parsed.payload
            } else {
              payload = parsed
            }
          } catch {
            // 无法解析，作为原始密文保留
            payload = { ciphertext: msg.ciphertext }
          }
        }
        // 如果 DB 的 signature / nonce 列有值，补充到 payload（新格式已包含在 JSON 中，
        // 这里主要处理旧格式中 JSON 内 payload 缺失或独立列有值的情况）
        if (!payload.signature && msg.signature) {
          payload.signature = typeof msg.signature === 'string'
            ? msg.signature
            : String.fromCharCode(...(msg.signature as unknown as number[]))
        }
        if (!payload.nonce && msg.nonce) {
          payload.nonce = typeof msg.nonce === 'string'
            ? msg.nonce
            : String.fromCharCode(...(msg.nonce as unknown as number[]))
        }

        const wsMsg: WSMessage = {
          type: msg.message_type === 'text' ? 'chat_message' : 'file_message',
          sender_id: msg.sender_id,
          target_id: msg.recipient_id,
          payload,
          timestamp: msg.timestamp,
        }
        addMessage(chatKey, wsMsg)
      }
      if (deliveredIds.length > 0) {
        await messagesAPI.markDelivered(deliveredIds)
      }
      return offlineMsgs
    } catch {
      return []
    }
  }

  function isUserOnline(userId: string): boolean {
    return onlineUsers.value.has(userId)
  }

  function setUserOnline(userId: string, online: boolean) {
    const newSet = new Set(onlineUsers.value)
    if (online) {
      newSet.add(userId)
    } else {
      newSet.delete(userId)
    }
    onlineUsers.value = newSet
  }

  function setOnlineUsers(users: string[]) {
    onlineUsers.value = new Set(users)
  }

  function addMessage(chatKey: string, message: WSMessage) {
    const newMap = new Map(messages.value)
    const existing = newMap.get(chatKey) || []
    existing.push(message)
    newMap.set(chatKey, existing)
    messages.value = newMap
    // 持久化到 localStorage，防止刷新丢失
    persistChatMessages(chatKey, existing)
  }

  function getChatKey(type: 'user' | 'group', id: string): string {
    return `${type}:${id}`
  }

  return {
    friends,
    pendingRequests,
    groups,
    onlineUsers,
    activeChat,
    messages,
    wsConnected,
    fetchFriends,
    fetchPendingRequests,
    sendFriendRequest,
    acceptFriendRequest,
    rejectFriendRequest,
    removeFriend,
    fetchGroups,
    createGroup,
    fetchOfflineMessages,
    isUserOnline,
    setUserOnline,
    setOnlineUsers,
    addMessage,
    getChatKey,
  }
})
