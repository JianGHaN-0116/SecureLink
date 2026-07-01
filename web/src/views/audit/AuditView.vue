<template>
  <div class="audit-view">
    <div class="page-header">
      <h2>安全审计日志</h2>
      <el-tag type="warning">管理员功能</el-tag>
    </div>

    <div class="filters">
      <el-select v-model="filterAction" placeholder="操作类型" clearable @change="fetchLogs">
        <el-option label="登录" value="login" />
        <el-option label="登出" value="logout" />
        <el-option label="Token刷新" value="token_refresh" />
        <el-option label="建立连接" value="connection" />
        <el-option label="文件上传" value="file_upload" />
        <el-option label="文件下载" value="file_download" />
        <el-option label="权限变更" value="permission_change" />
        <el-option label="管理员操作" value="admin_operation" />
        <el-option label="系统异常" value="system_error" />
      </el-select>

      <el-button @click="fetchLogs">
        <el-icon><Refresh /></el-icon>
        刷新
      </el-button>
    </div>

    <el-table :data="logs" stripe style="width: 100%" v-loading="loading">
      <el-table-column label="时间" width="180">
        <template #default="{ row }">
          {{ new Date(row.created_at).toLocaleString('zh-CN') }}
        </template>
      </el-table-column>
      <el-table-column prop="user_id" label="用户ID" width="280" />
      <el-table-column label="操作" width="140">
        <template #default="{ row }">
          <el-tag :type="getActionType(row.action)" size="small">
            {{ getActionLabel(row.action) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="resource" label="资源" width="120" />
      <el-table-column prop="ip_address" label="IP地址" width="140" />
      <el-table-column prop="details" label="详情" min-width="200">
        <template #default="{ row }">{{ row.details || '-' }}</template>
      </el-table-column>
    </el-table>

    <div class="pagination">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next"
        @change="fetchLogs"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { auditAPI } from '@/api'
import type { AuditLog } from '@/types'
import { Refresh } from '@element-plus/icons-vue'

const logs = ref<AuditLog[]>([])
const loading = ref(false)
const currentPage = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filterAction = ref('')

onMounted(() => {
  fetchLogs()
})

async function fetchLogs() {
  loading.value = true
  try {
    const response = await auditAPI.getLogs({
      page: currentPage.value,
      size: pageSize.value,
      action: filterAction.value || undefined,
    })
    logs.value = (response.data.data as AuditLog[]) || []
    total.value = (response.data as any).total || 0
  } catch {
    logs.value = []
  } finally {
    loading.value = false
  }
}

function getActionType(action: string): string {
  const map: Record<string, string> = {
    login: 'success',
    logout: 'info',
    token_refresh: 'warning',
    connection: '',
    file_upload: 'primary',
    file_download: 'primary',
    permission_change: 'danger',
    admin_operation: 'danger',
    system_error: 'danger',
  }
  return map[action] || 'info'
}

function getActionLabel(action: string): string {
  const map: Record<string, string> = {
    login: '登录',
    logout: '登出',
    token_refresh: 'Token刷新',
    connection: '建立连接',
    file_upload: '文件上传',
    file_download: '文件下载',
    permission_change: '权限变更',
    admin_operation: '管理员操作',
    system_error: '系统异常',
  }
  return map[action] || action
}
</script>

<style scoped>
.audit-view {
  padding: 24px;
  background: #fff;
  height: 100%;
  overflow-y: auto;
}

.page-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 24px;
}

.page-header h2 {
  font-size: 20px;
  color: #333;
}

.filters {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
