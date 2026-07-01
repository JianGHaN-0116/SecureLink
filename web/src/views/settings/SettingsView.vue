<template>
  <div class="settings-view">
    <div class="page-header">
      <h2>设置中心</h2>
    </div>

    <el-tabs>
      <el-tab-pane label="个人信息">
        <el-descriptions :column="1" border>
          <el-descriptions-item label="用户名">{{ authStore.user?.username }}</el-descriptions-item>
          <el-descriptions-item label="邮箱">{{ authStore.user?.email }}</el-descriptions-item>
          <el-descriptions-item label="角色">
            <el-tag>{{ authStore.user?.role === 'admin' ? '管理员' : '用户' }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="注册时间">
            {{ authStore.user?.created_at ? new Date(authStore.user.created_at).toLocaleString('zh-CN') : '-' }}
          </el-descriptions-item>
        </el-descriptions>
      </el-tab-pane>

      <el-tab-pane label="设备管理">
        <div v-if="devices.length === 0" class="empty-state">
          <p>加载中...</p>
        </div>
        <el-table :data="devices">
          <el-table-column prop="device_name" label="设备名称" />
          <el-table-column prop="device_type" label="类型" width="100" />
          <el-table-column label="可信状态" width="100">
            <template #default="{ row }">
              <el-tag :type="row.is_trusted ? 'success' : 'warning'" size="small">
                {{ row.is_trusted ? '可信' : '未验证' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="最后活跃" width="180">
            <template #default="{ row }">
              {{ new Date(row.last_seen_at).toLocaleString('zh-CN') }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button type="danger" text size="small" @click="revokeDevice(row.id)">撤销</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="安全设置">
        <div class="security-section">
          <h3>加密密钥</h3>
          <el-alert
            title="您的私钥存储在本地浏览器中，服务器永不接触您的私钥"
            type="success"
            :closable="false"
            show-icon
          />
          <div class="key-status">
            <div class="key-item">
              <span>加密密钥对 (ECDH P-256)</span>
              <el-tag :type="hasEncKey ? 'success' : 'danger'" size="small">
                {{ hasEncKey ? '已生成' : '未生成' }}
              </el-tag>
            </div>
            <div class="key-item">
              <span>签名密钥对 (ECDSA P-256)</span>
              <el-tag :type="hasSignKey ? 'success' : 'danger'" size="small">
                {{ hasSignKey ? '已生成' : '未生成' }}
              </el-tag>
            </div>
          </div>

          <el-divider />

          <h3>会话安全</h3>
          <ul class="security-list">
            <li>
              <el-icon><Check /></el-icon>
              前向保密 (PFS)：每次会话使用独立密钥
            </li>
            <li>
              <el-icon><Check /></el-icon>
              AES-256-GCM 加密：所有消息端到端加密
            </li>
            <li>
              <el-icon><Check /></el-icon>
              数字签名：每条消息均经过签名验证
            </li>
            <li>
              <el-icon><Check /></el-icon>
              防重放攻击：消息包含时间戳和序列号
            </li>
          </ul>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { userAPI } from '@/api'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { Device } from '@/types'
import { Check } from '@element-plus/icons-vue'

const authStore = useAuthStore()
const devices = ref<Device[]>([])
const hasEncKey = ref(!!localStorage.getItem('enc_private_key'))
const hasSignKey = ref(!!localStorage.getItem('sign_private_key'))

onMounted(async () => {
  await fetchDevices()
})

async function fetchDevices() {
  try {
    const response = await userAPI.getDevices()
    devices.value = (response.data.data as Device[]) || []
  } catch {
    // ignore
  }
}

async function revokeDevice(deviceId: string) {
  try {
    await ElMessageBox.confirm('确定要撤销此设备吗？该设备将无法再访问您的账号。', '撤销设备', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }

  try {
    await userAPI.revokeDevice(deviceId)
    ElMessage.success('设备已撤销')
    await fetchDevices()
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.message || '操作失败')
  }
}
</script>

<style scoped>
.settings-view {
  padding: 24px;
  background: #fff;
  height: 100%;
  overflow-y: auto;
}

.page-header h2 {
  font-size: 20px;
  color: #333;
  margin-bottom: 24px;
}

.security-section h3 {
  font-size: 16px;
  margin: 16px 0 12px;
  color: #333;
}

.key-status {
  margin-top: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.key-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  background: #f8f9fa;
  border-radius: 8px;
}

.security-list {
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.security-list li {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: #555;
}

.security-list li .el-icon {
  color: #16a34a;
}
</style>
