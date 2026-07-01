<template>
  <div class="groups-view">
    <div class="page-header">
      <h2>群组管理</h2>
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon>
        创建群组
      </el-button>
    </div>

    <div v-if="chatStore.groups.length === 0" class="empty-state">
      <el-icon :size="48"><Grid /></el-icon>
      <p>暂无群组</p>
      <span>创建一个群组，开始群聊</span>
    </div>

    <div class="group-grid">
      <div
        v-for="group in chatStore.groups"
        :key="group.id"
        class="group-card"
        @click="$router.push(`/chat/group/${group.id}`)"
      >
        <el-avatar :size="48" shape="square">
          <el-icon :size="24"><Grid /></el-icon>
        </el-avatar>
        <div class="group-info">
          <span class="group-name">{{ group.name }}</span>
          <span class="group-desc">{{ group.description || '暂无简介' }}</span>
          <span class="group-meta">{{ group.max_members }} 人上限</span>
        </div>
        <el-tag size="small">进入群聊</el-tag>
      </div>
    </div>

    <!-- 创建群组对话框 -->
    <el-dialog v-model="showCreateDialog" title="创建群组" width="440px">
      <el-form :model="createForm" label-position="top">
        <el-form-item label="群组名称" required>
          <el-input v-model="createForm.name" placeholder="请输入群组名称" maxlength="128" />
        </el-form-item>
        <el-form-item label="群组简介">
          <el-input v-model="createForm.description" type="textarea" :rows="3" placeholder="群组简介（可选）" />
        </el-form-item>
        <el-form-item label="最大成员数">
          <el-input-number v-model="createForm.maxMembers" :min="2" :max="500" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" :loading="creating" @click="handleCreateGroup">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, reactive } from 'vue'
import { useChatStore } from '@/stores/chat'
import { ElMessage } from 'element-plus'
import { Plus, Grid } from '@element-plus/icons-vue'

const chatStore = useChatStore()
const showCreateDialog = ref(false)
const creating = ref(false)

const createForm = reactive({
  name: '',
  description: '',
  maxMembers: 200,
})

onMounted(() => {
  chatStore.fetchGroups()
})

async function handleCreateGroup() {
  if (!createForm.name.trim()) {
    ElMessage.warning('请输入群组名称')
    return
  }

  creating.value = true
  try {
    await chatStore.createGroup(createForm.name, createForm.description, createForm.maxMembers)
    ElMessage.success('群组创建成功')
    showCreateDialog.value = false
    createForm.name = ''
    createForm.description = ''
    createForm.maxMembers = 200
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.message || '创建失败')
  } finally {
    creating.value = false
  }
}
</script>

<style scoped>
.groups-view {
  padding: 24px;
  background: #fff;
  height: 100%;
  overflow-y: auto;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 24px;
}

.page-header h2 {
  font-size: 20px;
  color: #333;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 80px 20px;
  color: #999;
  gap: 8px;
}

.empty-state p {
  font-size: 16px;
  font-weight: 500;
}

.group-grid {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.group-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 16px 20px;
  background: #f8f9fa;
  border-radius: 12px;
  cursor: pointer;
  transition: background 0.2s;
}

.group-card:hover {
  background: #e8f0fe;
}

.group-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.group-name {
  font-size: 15px;
  font-weight: 600;
  color: #333;
}

.group-desc {
  font-size: 13px;
  color: #888;
}

.group-meta {
  font-size: 12px;
  color: #aaa;
}
</style>
