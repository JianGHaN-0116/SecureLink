<template>
  <div class="chat-view">
    <!-- 会话列表 -->
    <div v-if="chatStore.friends.length > 0" class="conversation-list">
      <div class="list-header">
        <h3>消息</h3>
      </div>
      <div
        v-for="friend in chatStore.friends"
        :key="friend.id"
        class="conversation-item"
        :class="{ active: activeChat === friend.id }"
        @click="openChat(friend)"
      >
        <div class="conv-avatar">
          <el-avatar :size="48">{{ friend.username[0]?.toUpperCase() }}</el-avatar>
          <span
            class="online-dot"
            :class="chatStore.isUserOnline(friend.id) ? 'online' : 'offline'"
          ></span>
        </div>
        <div class="conv-info">
          <div class="conv-top">
            <span class="conv-name">{{ friend.username }}</span>
            <span class="conv-time">{{ getLastTime(friend.id) }}</span>
          </div>
          <div class="conv-bottom">
            <span class="conv-preview">{{ getLastMessage(friend.id) }}</span>
            <el-tag
              :type="chatStore.isUserOnline(friend.id) ? 'success' : 'info'"
              size="small"
              class="conv-status"
            >
              {{ chatStore.isUserOnline(friend.id) ? '在线' : '离线' }}
            </el-tag>
          </div>
        </div>
      </div>
    </div>

    <!-- 欢迎页（无好友时显示） -->
    <div v-else class="welcome-screen">
      <div class="welcome-icon">
        <el-icon :size="64"><ChatDotRound /></el-icon>
      </div>
      <h2>欢迎使用 SecureLink</h2>
      <p>基于零信任架构的端到端加密即时通讯平台</p>
      <div class="feature-list">
        <div class="feature-item">
          <el-icon><Lock /></el-icon>
          <span>端到端加密 (E2EE)</span>
        </div>
        <div class="feature-item">
          <el-icon><Key /></el-icon>
          <span>数字签名验证</span>
        </div>
        <div class="feature-item">
          <el-icon><Clock /></el-icon>
          <span>前向保密 (PFS)</span>
        </div>
        <div class="feature-item">
          <el-icon><Document /></el-icon>
          <span>离线消息密文存储</span>
        </div>
      </div>
      <div class="quick-actions">
        <el-button type="primary" @click="$router.push('/friends')">
          添加好友
        </el-button>
        <el-button @click="$router.push('/groups')">
          管理群组
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useChatStore } from '@/stores/chat'
import type { User } from '@/types'
import { ChatDotRound, Lock, Key, Clock, Document } from '@element-plus/icons-vue'

const router = useRouter()
const chatStore = useChatStore()

const activeChat = computed(() => {
  // 可以从路由或 store 获取当前活跃聊天
  return chatStore.activeChat?.id || ''
})

function openChat(friend: User) {
  chatStore.activeChat = { type: 'user', id: friend.id }
  router.push(`/chat/user/${friend.id}`)
}

function getLastMessage(friendId: string): string {
  const chatKey = chatStore.getChatKey('user', friendId)
  const msgs = chatStore.messages.get(chatKey)
  if (!msgs || msgs.length === 0) return '暂无消息'
  const last = msgs[msgs.length - 1]
  if (last.payload?.text) return last.payload.text
  return '[加密消息]'
}

function getLastTime(friendId: string): string {
  const chatKey = chatStore.getChatKey('user', friendId)
  const msgs = chatStore.messages.get(chatKey)
  if (!msgs || msgs.length === 0) return ''
  const last = msgs[msgs.length - 1]
  return formatTime(last.timestamp)
}

function formatTime(ts: number): string {
  const date = new Date(ts)
  const now = new Date()
  const diff = now.getTime() - date.getTime()
  const oneDay = 24 * 60 * 60 * 1000

  if (diff < oneDay && date.getDate() === now.getDate()) {
    return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  } else if (diff < 2 * oneDay) {
    return '昨天'
  } else if (diff < 7 * oneDay) {
    const days = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
    return days[date.getDay()]
  } else {
    return `${date.getMonth() + 1}/${date.getDate()}`
  }
}
</script>

<style scoped>
.chat-view {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: #fff;
}

/* 会话列表 */
.conversation-list {
  flex: 1;
  overflow-y: auto;
}

.list-header {
  padding: 16px 20px 12px;
  border-bottom: 1px solid #f0f0f0;
  position: sticky;
  top: 0;
  background: #fff;
  z-index: 1;
}

.list-header h3 {
  font-size: 18px;
  font-weight: 700;
  color: #1a1a1a;
}

.conversation-item {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 14px 20px;
  cursor: pointer;
  transition: background 0.15s;
  border-bottom: 1px solid #f5f5f5;
}

.conversation-item:hover {
  background: #f0f7ff;
}

.conversation-item.active {
  background: #e8f0fe;
}

.conv-avatar {
  position: relative;
  flex-shrink: 0;
}

.online-dot {
  position: absolute;
  bottom: 2px;
  right: 2px;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  border: 2px solid #fff;
}

.online-dot.online {
  background: #16a34a;
}

.online-dot.offline {
  background: #ccc;
}

.conv-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.conv-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.conv-name {
  font-size: 15px;
  font-weight: 600;
  color: #222;
}

.conv-time {
  font-size: 12px;
  color: #999;
  flex-shrink: 0;
  margin-left: 8px;
}

.conv-bottom {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.conv-preview {
  font-size: 13px;
  color: #888;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 220px;
}

.conv-status {
  flex-shrink: 0;
  margin-left: 8px;
}

/* 欢迎页 */
.welcome-screen {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  text-align: center;
  max-width: 500px;
  margin: 0 auto;
  padding: 40px;
}

.welcome-icon {
  color: #1a73e8;
  margin-bottom: 24px;
}

.welcome-screen h2 {
  font-size: 24px;
  color: #333;
  margin-bottom: 8px;
}

.welcome-screen p {
  color: #999;
  font-size: 14px;
  margin-bottom: 40px;
}

.feature-list {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  margin-bottom: 40px;
  text-align: left;
  width: 100%;
}

.feature-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: #f5f7fa;
  border-radius: 8px;
  font-size: 13px;
  color: #555;
}

.feature-item .el-icon {
  color: #16a34a;
}

.quick-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
}
</style>
