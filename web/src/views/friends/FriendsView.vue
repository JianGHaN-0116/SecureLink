<template>
  <div class="friends-view">
    <div class="page-header">
      <h2>好友管理</h2>
    </div>

    <el-tabs v-model="activeTab">
      <!-- 好友列表 -->
      <el-tab-pane label="我的好友" name="friends">
        <div class="search-bar">
          <el-input
            v-model="searchQuery"
            placeholder="搜索添加好友..."
            :prefix-icon="Search"
            clearable
            @keyup.enter="searchUsers"
          />
          <el-button type="primary" @click="searchUsers">搜索</el-button>
        </div>

        <el-table v-if="searchResults.length > 0" :data="searchResults" style="margin-bottom: 16px">
          <el-table-column prop="username" label="用户名" />
          <el-table-column prop="email" label="邮箱" />
          <el-table-column label="操作" width="120">
            <template #default="{ row }">
              <el-button size="small" type="primary" @click="addFriend(row.id)">
                添加好友
              </el-button>
            </template>
          </el-table-column>
        </el-table>

        <div v-if="chatStore.friends.length === 0" class="empty-state">
          <el-icon :size="48"><UserFilled /></el-icon>
          <p>暂无好友</p>
          <span>搜索用户并添加好友，开始安全聊天</span>
        </div>

        <div class="friend-list">
          <div
            v-for="friend in chatStore.friends"
            :key="friend.id"
            class="friend-card"
            @click="$router.push(`/chat/user/${friend.id}`)"
          >
            <el-avatar :size="44">{{ friend.username[0]?.toUpperCase() }}</el-avatar>
            <div class="friend-info">
              <span class="friend-name">{{ friend.username }}</span>
              <span class="friend-status">
                <el-tag :type="chatStore.isUserOnline(friend.id) ? 'success' : 'info'" size="small">
                  {{ chatStore.isUserOnline(friend.id) ? '在线' : '离线' }}
                </el-tag>
              </span>
            </div>
            <el-button
              type="danger"
              text
              size="small"
              @click.stop="removeFriend(friend.id)"
            >
              <el-icon><Delete /></el-icon>
            </el-button>
          </div>
        </div>
      </el-tab-pane>

      <!-- 待处理请求 -->
      <el-tab-pane :label="`好友请求 (${chatStore.pendingRequests.length})`" name="pending">
        <div v-if="chatStore.pendingRequests.length === 0" class="empty-state">
          <el-icon :size="48"><Bell /></el-icon>
          <p>暂无好友请求</p>
        </div>

        <div
          v-for="req in chatStore.pendingRequests"
          :key="req.id"
          class="request-card"
        >
          <el-avatar :size="40">{{ req.username[0]?.toUpperCase() }}</el-avatar>
          <div class="request-info">
            <span class="request-name">{{ req.username }}</span>
            <span class="request-email">{{ req.email }}</span>
          </div>
          <div class="request-actions">
            <el-button type="success" size="small" @click="acceptRequest(req.id)">接受</el-button>
            <el-button type="danger" size="small" @click="rejectRequest(req.id)">拒绝</el-button>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useChatStore } from '@/stores/chat'
import { userAPI } from '@/api'
import { ElMessage } from 'element-plus'
import type { User } from '@/types'
import { Search, UserFilled, Bell, Delete } from '@element-plus/icons-vue'

const chatStore = useChatStore()
const activeTab = ref('friends')
const searchQuery = ref('')
const searchResults = ref<User[]>([])

onMounted(() => {
  chatStore.fetchFriends()
  chatStore.fetchPendingRequests()
})

async function searchUsers() {
  if (!searchQuery.value.trim()) return
  try {
    const response = await userAPI.searchUsers(searchQuery.value)
    searchResults.value = (response.data.data as User[]) || []
  } catch {
    ElMessage.error('搜索失败')
  }
}

async function addFriend(userId: string) {
  try {
    await chatStore.sendFriendRequest(userId)
    ElMessage.success('好友请求已发送')
    searchResults.value = []
    searchQuery.value = ''
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.message || '添加失败')
  }
}

async function acceptRequest(userId: string) {
  try {
    await chatStore.acceptFriendRequest(userId)
    ElMessage.success('已接受好友请求')
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.message || '操作失败')
  }
}

async function rejectRequest(userId: string) {
  try {
    await chatStore.rejectFriendRequest(userId)
    ElMessage.success('已拒绝好友请求')
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.message || '操作失败')
  }
}

async function removeFriend(userId: string) {
  try {
    await chatStore.removeFriend(userId)
    ElMessage.success('已删除好友')
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.message || '删除失败')
  }
}
</script>

<style scoped>
.friends-view {
  padding: 24px;
  background: #fff;
  height: 100%;
  overflow-y: auto;
}

.page-header h2 {
  font-size: 20px;
  color: #333;
  margin-bottom: 20px;
}

.search-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
}

.search-bar .el-input {
  flex: 1;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 20px;
  color: #999;
  gap: 8px;
}

.empty-state p {
  font-size: 16px;
  font-weight: 500;
}

.empty-state span {
  font-size: 13px;
}

.friend-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.friend-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 14px 16px;
  background: #f8f9fa;
  border-radius: 10px;
  cursor: pointer;
  transition: background 0.2s;
}

.friend-card:hover {
  background: #e8f0fe;
}

.friend-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.friend-name {
  font-size: 14px;
  font-weight: 600;
  color: #333;
}

.request-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 14px 16px;
  background: #f8f9fa;
  border-radius: 10px;
  margin-bottom: 8px;
}

.request-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.request-name {
  font-size: 14px;
  font-weight: 600;
}

.request-email {
  font-size: 12px;
  color: #999;
}

.request-actions {
  display: flex;
  gap: 8px;
}
</style>
