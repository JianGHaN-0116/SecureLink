<template>
  <div class="chat-layout">
    <!-- 侧边栏 -->
    <aside class="sidebar">
      <div class="sidebar-header">
        <h2>SecureLink</h2>
        <el-tag :type="wsConnected ? 'success' : 'danger'" size="small">
          {{ wsConnected ? '已连接' : '未连接' }}
        </el-tag>
      </div>

      <!-- 用户信息 -->
      <div class="user-info">
        <el-avatar :size="36">{{ authStore.user?.username?.[0]?.toUpperCase() }}</el-avatar>
        <div class="user-detail">
          <span class="username">{{ authStore.user?.username }}</span>
          <span class="role">{{ authStore.user?.role === 'admin' ? '管理员' : '用户' }}</span>
        </div>
      </div>

      <!-- 导航菜单 -->
      <el-menu
        :default-active="activeMenu"
        router
        class="sidebar-menu"
        background-color="#ffffff"
      >
        <el-menu-item index="/">
          <el-icon><ChatDotRound /></el-icon>
          <span>聊天</span>
        </el-menu-item>
        <el-menu-item index="/friends">
          <el-icon><UserFilled /></el-icon>
          <span>好友</span>
          <el-badge v-if="chatStore.pendingRequests.length > 0" :value="chatStore.pendingRequests.length" class="badge" />
        </el-menu-item>
        <el-menu-item index="/groups">
          <el-icon><Grid /></el-icon>
          <span>群组</span>
        </el-menu-item>
        <el-menu-item index="/files">
          <el-icon><Folder /></el-icon>
          <span>文件</span>
        </el-menu-item>
        <el-menu-item index="/settings">
          <el-icon><Setting /></el-icon>
          <span>设置</span>
        </el-menu-item>
        <el-menu-item index="/verify">
          <el-icon><CircleCheck /></el-icon>
          <span>加密验证</span>
        </el-menu-item>
        <el-menu-item v-if="authStore.user?.role === 'admin'" index="/audit">
          <el-icon><DocumentChecked /></el-icon>
          <span>审计日志</span>
        </el-menu-item>
      </el-menu>

      <div class="sidebar-footer">
        <el-button type="danger" text @click="handleLogout">
          <el-icon><SwitchButton /></el-icon>
          退出登录
        </el-button>
      </div>
    </aside>

    <!-- 主内容区 -->
    <main class="main-content">
      <router-view />
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useChatStore } from '@/stores/chat'
import wsClient from '@/utils/websocket'
import { ElMessageBox } from 'element-plus'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const chatStore = useChatStore()

const wsConnected = ref(false)

const activeMenu = computed(() => {
  const path = route.path
  if (path.startsWith('/chat') || path === '/') return '/'
  if (path.startsWith('/friends')) return '/friends'
  if (path.startsWith('/groups')) return '/groups'
  if (path.startsWith('/files')) return '/files'
  if (path.startsWith('/settings')) return '/settings'
  if (path.startsWith('/verify')) return '/verify'
  if (path.startsWith('/audit')) return '/audit'
  return '/'
})

onMounted(async () => {
  await authStore.fetchProfile()

  wsClient.setStatusHandler((connected) => {
    wsConnected.value = connected
  })

  // 处理在线状态消息
  wsClient.on('presence', (msg: any) => {
    chatStore.setUserOnline(msg.user_id, msg.online)
  })
  wsClient.on('online_users', (msg: any) => {
    if (msg.users && Array.isArray(msg.users)) {
      chatStore.setOnlineUsers(msg.users)
    }
  })

  // 全局消息处理：始终将收到的消息存入 store
  wsClient.on('chat_message', (msg: any) => {
    if (msg.sender_id && msg.target_id) {
      // 判断聊天的对方：如果发送者是当前用户（多设备同步），则对方是 target_id；
      // 否则对方是 sender_id
      const currentUserId = authStore.user?.id
      const peerId = msg.sender_id === currentUserId ? msg.target_id : msg.sender_id
      const chatKey = chatStore.getChatKey('user', peerId)
      chatStore.addMessage(chatKey, msg)
    }
  })
  wsClient.on('group_message', (msg: any) => {
    if (msg.group_id) {
      const chatKey = chatStore.getChatKey('group', msg.group_id)
      chatStore.addMessage(chatKey, msg)
    }
  })

  if (authStore.accessToken) {
    wsClient.connect(authStore.accessToken)
  }

  // 加载数据
  chatStore.fetchFriends()
  chatStore.fetchPendingRequests()
  chatStore.fetchGroups()
  chatStore.fetchOfflineMessages()
})

async function handleLogout() {
  try {
    await ElMessageBox.confirm('确定要退出登录吗？', '退出确认', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }

  wsClient.disconnect()
  await authStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.chat-layout {
  display: flex;
  height: 100vh;
  background: var(--securelink-bg);
}

.sidebar {
  width: 280px;
  display: flex;
  flex-direction: column;
  background: var(--securelink-sidebar);
  border-right: 1px solid #e8e8e8;
}

.sidebar-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px;
  border-bottom: 1px solid #f0f0f0;
}

.sidebar-header h2 {
  font-size: 18px;
  color: #1a73e8;
  margin: 0;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 20px;
  border-bottom: 1px solid #f0f0f0;
}

.user-detail {
  display: flex;
  flex-direction: column;
}

.username {
  font-size: 14px;
  font-weight: 600;
  color: #333;
}

.role {
  font-size: 12px;
  color: #999;
}

.sidebar-menu {
  flex: 1;
  border-right: none;
}

.sidebar-menu .badge {
  margin-left: auto;
}

.sidebar-footer {
  padding: 12px 20px;
  border-top: 1px solid #f0f0f0;
}

.main-content {
  flex: 1;
  overflow: hidden;
}
</style>
