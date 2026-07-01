<template>
  <div class="chat-detail">
    <div class="chat-header">
      <el-button text @click="$router.push('/')">
        <el-icon><ArrowLeft /></el-icon>
      </el-button>
      <span class="chat-title">聊天详情</span>
      <el-tag v-if="isOnline" type="success" size="small">在线</el-tag>
      <el-tag v-else type="info" size="small">离线</el-tag>
    </div>

    <div class="chat-messages" ref="messagesContainer">
      <div v-if="messages.length === 0" class="empty-chat">
        <el-icon :size="48"><ChatLineSquare /></el-icon>
        <p>暂无消息，开始安全对话</p>
        <span class="encrypted-notice">
          <el-icon><Lock /></el-icon>
          所有消息采用 AES-256-GCM 端到端加密
        </span>
      </div>

      <div
        v-for="(msg, index) in messages"
        :key="index"
        :class="['message', msg.sender_id === authStore.user?.id ? 'message-self' : 'message-peer']"
      >
        <div class="message-content">
          <div class="message-text">
            <el-icon v-if="msg.payload?._encrypted || msg.payload?.ciphertext" class="lock-icon"><Lock /></el-icon>
            <el-icon v-if="msg.payload?._signatureValid === true" class="sig-ok" title="签名已验证"><CircleCheck /></el-icon>
            <el-icon v-if="msg.payload?._signatureValid === false" class="sig-bad" title="签名无效！"><WarningFilled /></el-icon>
            {{ msg.payload?.text || '[加密消息]' }}
          </div>
          <div class="message-meta">
            <span class="message-time">{{ formatTime(msg.timestamp) }}</span>
            <el-icon v-if="msg.sender_id === authStore.user?.id" class="check-icon"><Check /></el-icon>
          </div>
        </div>
      </div>
    </div>

    <div class="chat-input">
      <el-input
        v-model="inputText"
        type="textarea"
        :rows="2"
        placeholder="输入消息（自动端到端加密）..."
        @keyup.enter.exact="sendMessage"
        resize="none"
      />
      <el-button type="primary" @click="sendMessage" :disabled="!inputText.trim()">
        <el-icon><Promotion /></el-icon>
        发送
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useChatStore } from '@/stores/chat'
import wsClient from '@/utils/websocket'
import { encryptForPeer, decryptFromPeer, canEncrypt, signForPeer, verifyFromPeer } from '@/utils/e2ee'
import type { WSMessage, User } from '@/types'

const route = useRoute()
const authStore = useAuthStore()
const chatStore = useChatStore()

const inputText = ref('')
const messages = ref<WSMessage[]>([])
const messagesContainer = ref<HTMLElement>()
const chatType = route.params.type as string
const chatId = route.params.id as string

const isOnline = ref(false)

onMounted(async () => {
  const chatKey = chatStore.getChatKey(chatType as 'user' | 'group', chatId)
  const existing = chatStore.messages.get(chatKey)
  if (existing) {
    // 对已存储的密文消息尝试解密
    messages.value = await decryptStoredMessages(existing)
  }

  // 好友列表可能尚未加载完成，此时解密会因缺少公钥而静默跳过。
  // 监听好友列表变化，一旦加载完成就对尚未解密的消息重新尝试解密。
  const stopWatch = watch(
    () => chatStore.friends,
    async (newFriends) => {
      if (chatType !== 'user') return
      if (!newFriends || newFriends.length === 0) return
      // 直接尝试解密当前视图中的未解密消息
      const decrypted = await decryptStoredMessages(messages.value)
      // 仅当确实有变化时才更新（避免触发不必要的重渲染）
      const hasChange = decrypted.some((m, i) => m.payload?.text !== messages.value[i]?.payload?.text)
      if (hasChange) {
        messages.value = decrypted
      }
      // 若全部已解密则停止监听
      const stillEncrypted = decrypted.some(m => m.payload?.ciphertext && !m.payload?.text)
      if (!stillEncrypted) {
        stopWatch()
      }
    },
    { deep: true }
  )

  isOnline.value = chatType === 'user' ? chatStore.isUserOnline(chatId) : false

  // 监听新消息
  wsClient.on('chat_message', handleIncomingMessage)
  wsClient.on('group_message', handleIncomingMessage)

  scrollToBottom()
})

onUnmounted(() => {
  wsClient.off('chat_message', handleIncomingMessage)
  wsClient.off('group_message', handleIncomingMessage)
})

/**
 * 解密已存储的消息列表中的密文消息
 */
async function decryptStoredMessages(msgs: WSMessage[]): Promise<WSMessage[]> {
  if (chatType !== 'user') return [...msgs]

  const friend = chatStore.friends.find((f: User) => f.id === chatId)
  if (!friend?.public_key) return [...msgs]

  const decrypted: WSMessage[] = []
  for (const msg of msgs) {
    if (msg.payload?.ciphertext && msg.payload?.iv && !msg.payload?.text) {
      // 自己发的消息使用 chatId 作为 peerUserId 以匹配加密时使用的 key
      const peerId = msg.sender_id === authStore.user?.id ? chatId : (msg.sender_id || chatId)
      const plaintext = await decryptFromPeer(
        peerId,
        friend.public_key,
        msg.payload.ciphertext,
        msg.payload.iv
      )
      if (plaintext) {
        const result: any = { text: plaintext, _encrypted: true }

        // 验签：非自己发的消息，用发送者公钥验签
        if (msg.sender_id !== authStore.user?.id && msg.payload.signature && friend.sign_key) {
          const sigValid = await verifyFromPeer(friend.sign_key, plaintext, msg.payload.signature)
          result._signatureValid = sigValid
        }

        decrypted.push({ ...msg, payload: result })
        continue
      }
    }
    decrypted.push({ ...msg })
  }
  return decrypted
}

async function handleIncomingMessage(msg: WSMessage) {
  const currentUserId = authStore.user?.id
  // 私聊：接收来自对方的消息，或来自自己其他设备的同步消息
  const isUserChat =
    (chatType === 'user' && msg.sender_id === chatId) ||
    (chatType === 'user' && msg.sender_id === currentUserId && msg.target_id === chatId)
  // 群聊：只要 group_id 匹配
  const isGroupChat = chatType === 'group' && msg.group_id === chatId

  if (!isUserChat && !isGroupChat) return

  // 尝试解密（私聊 + 有密文）
  if (chatType === 'user' && msg.payload?.ciphertext && msg.payload?.iv) {
    // 对方发送的消息：sender_id 即对方；自己其他设备同步的消息：target_id 即对方
    const peerId = msg.sender_id === currentUserId ? msg.target_id : msg.sender_id
    const friend = chatStore.friends.find((f: User) => f.id === peerId)
    if (friend?.public_key) {
      const plaintext = await decryptFromPeer(
        peerId!,
        friend.public_key,
        msg.payload.ciphertext,
        msg.payload.iv
      )
      if (plaintext) {
        const result: any = { text: plaintext, _encrypted: true }

        // 验签：非自己发的消息，用发送者公钥验签
        if (msg.sender_id !== currentUserId && msg.payload.signature && friend.sign_key) {
          const sigValid = await verifyFromPeer(friend.sign_key, plaintext, msg.payload.signature)
          result._signatureValid = sigValid
        }

        msg = { ...msg, payload: result }
      }
    }
  }

  const chatKey = chatStore.getChatKey(chatType as 'user' | 'group', chatId)
  messages.value.push(msg)
  // 注意：不在此处 addMessage，ChatLayout 的全局 handler 已负责存入 store
  scrollToBottom()
}

async function sendMessage() {
  const text = inputText.value.trim()
  if (!text) return

  let payload: any = { text }
  let encrypted = false

  // 私聊：尝试端到端加密
  if (chatType === 'user') {
    const friend = chatStore.friends.find((f: User) => f.id === chatId)
    if (friend?.public_key && await canEncrypt()) {
      const result = await encryptForPeer(chatId, friend.public_key, text)
      if (result) {
        payload = { ciphertext: result.ciphertext, iv: result.iv, nonce: result.nonce }
        encrypted = true

        // 数字签名
        const sig = await signForPeer(text)
        if (sig) {
          payload.signature = sig
        }
      }
    }
  }

  const msg: WSMessage = {
    type: chatType === 'user' ? 'chat_message' : 'group_message',
    target_id: chatType === 'user' ? chatId : undefined,
    group_id: chatType === 'group' ? chatId : undefined,
    payload,
    timestamp: Date.now(),
  }

  // 本地显示：加密消息在本地保留明文 + 加密标记
  const displayPayload = encrypted ? { text, _encrypted: true } : payload
  messages.value.push({ ...msg, sender_id: authStore.user?.id, payload: displayPayload })
  wsClient.send(msg)
  chatStore.addMessage(chatStore.getChatKey(chatType as 'user' | 'group', chatId), { ...msg, sender_id: authStore.user?.id })

  inputText.value = ''
  scrollToBottom()
}

function scrollToBottom() {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
    }
  })
}

function formatTime(ts: number): string {
  return new Date(ts).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}
</script>

<style scoped>
.chat-detail {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: #fff;
}

.chat-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 20px;
  border-bottom: 1px solid #e8e8e8;
  background: #fff;
}

.chat-title {
  font-size: 16px;
  font-weight: 600;
  flex: 1;
}

.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
  background: #f0f2f5;
}

.empty-chat {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #999;
  gap: 12px;
}

.encrypted-notice {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #16a34a;
}

.message {
  display: flex;
  margin-bottom: 16px;
}

.message-self {
  justify-content: flex-end;
}

.message-peer {
  justify-content: flex-start;
}

.message-content {
  max-width: 60%;
  padding: 10px 16px;
  border-radius: 12px;
  background: #fff;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.08);
}

.message-self .message-content {
  background: #1a73e8;
  color: #fff;
}

.message-text {
  font-size: 14px;
  line-height: 1.6;
  word-break: break-all;
}

.lock-icon {
  font-size: 12px;
  margin-right: 4px;
  color: #16a34a;
  vertical-align: -1px;
}

.sig-ok {
  font-size: 12px;
  margin-right: 4px;
  color: #16a34a;
  vertical-align: -1px;
}

.sig-bad {
  font-size: 12px;
  margin-right: 4px;
  color: #dc2626;
  vertical-align: -1px;
}

.message-self .lock-icon {
  color: rgba(255, 255, 255, 0.9);
}

.message-meta {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 4px;
  font-size: 11px;
  color: #999;
}

.message-self .message-meta {
  color: rgba(255, 255, 255, 0.7);
}

.chat-input {
  display: flex;
  gap: 12px;
  padding: 16px 20px;
  border-top: 1px solid #e8e8e8;
  background: #fff;
}

.chat-input .el-button {
  align-self: flex-end;
}
</style>
