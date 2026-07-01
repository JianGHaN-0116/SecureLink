<template>
  <div class="files-view">
    <div class="page-header">
      <h2>文件管理</h2>
      <el-upload
        :auto-upload="false"
        :show-file-list="false"
        :on-change="handleFileSelect"
      >
        <el-button type="primary">
          <el-icon><Upload /></el-icon>
          上传文件
        </el-button>
      </el-upload>
    </div>

    <div v-if="files.length === 0" class="empty-state">
      <el-icon :size="48"><Folder /></el-icon>
      <p>暂无文件</p>
      <span>上传的文件将自动进行 AES-256-GCM 加密</span>
    </div>

    <el-table :data="files" style="width: 100%">
      <el-table-column prop="original_name" label="文件名" min-width="200">
        <template #default="{ row }">
          <div class="file-name-cell">
            <el-icon><Document /></el-icon>
            <span>{{ row.original_name }}</span>
            <el-tooltip content="已加密存储" placement="top">
              <el-icon class="lock-icon"><Lock /></el-icon>
            </el-tooltip>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="大小" width="100">
        <template #default="{ row }">{{ formatSize(row.file_size) }}</template>
      </el-table-column>
      <el-table-column prop="mime_type" label="类型" width="120" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 'completed' ? 'success' : 'warning'" size="small">
            {{ row.status === 'completed' ? '已完成' : '上传中' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="上传时间" width="180">
        <template #default="{ row }">
          {{ new Date(row.uploaded_at).toLocaleString('zh-CN') }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="180" fixed="right">
        <template #default="{ row }">
          <template v-if="row.status === 'completed'">
            <el-button
              type="primary"
              size="small"
              text
              @click="downloadFile(row, 'plain')"
              :loading="downloadingFiles.has(row.id)"
            >
              <el-icon><Download /></el-icon>
              明文
            </el-button>
            <el-button
              type="warning"
              size="small"
              text
              @click="downloadFile(row, 'encrypted')"
              :loading="downloadingFiles.has(row.id)"
            >
              <el-icon><Lock /></el-icon>
              密文
            </el-button>
          </template>
        </template>
      </el-table-column>
    </el-table>

    <!-- 上传进度对话框 -->
    <el-dialog v-model="showUploadDialog" title="文件上传" width="480px" :close-on-click-modal="false">
      <div class="upload-progress">
        <span>正在加密并上传: {{ uploadingFile?.name }}</span>
        <el-progress :percentage="uploadProgress" :status="uploadStatus" />
        <p class="encrypt-notice">
          <el-icon><Lock /></el-icon>
          正在使用 AES-256-GCM 进行端到端加密
        </p>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { filesAPI } from '@/api'
import { ElMessage } from 'element-plus'
import type { FileMetadata } from '@/types'
import {
  sha256,
  generateFileKey,
  exportFileKey,
  importFileKey,
  encryptFileData,
  decryptFileData,
  arrayBufferToBase64,
  base64ToArrayBuffer,
  base64ToUint8Array,
} from '@/utils/crypto'
import { Upload, Folder, Document, Lock, Download } from '@element-plus/icons-vue'

const FILE_KEY_PREFIX = 'file_key_'

// 存储文件加密密钥和 IV 到 localStorage
function saveFileKey(fileId: string, keyRaw: ArrayBuffer, iv: Uint8Array) {
  const data = {
    key: arrayBufferToBase64(keyRaw),
    iv: Array.from(iv), // IV 存储为数组
  }
  localStorage.setItem(FILE_KEY_PREFIX + fileId, JSON.stringify(data))
}

// 从 localStorage 读取文件加密密钥和 IV
function loadFileKey(fileId: string): { key: ArrayBuffer; iv: Uint8Array } | null {
  try {
    const raw = localStorage.getItem(FILE_KEY_PREFIX + fileId)
    if (!raw) return null
    const data = JSON.parse(raw)
    return {
      key: base64ToArrayBuffer(data.key),
      iv: new Uint8Array(data.iv),
    }
  } catch {
    return null
  }
}

const files = ref<FileMetadata[]>([])
const showUploadDialog = ref(false)
const uploadingFile = ref<File | null>(null)
const uploadProgress = ref(0)
const uploadStatus = ref<'success' | 'exception' | 'warning' | undefined>()
const downloadingFiles = ref<Set<string>>(new Set())

onMounted(async () => {
  await fetchFiles()
})

async function fetchFiles() {
  try {
    const response = await filesAPI.getFiles(1, 50)
    files.value = (response.data.data as FileMetadata[]) || []
  } catch {
    // ignore
  }
}

async function handleFileSelect(uploadFile: any) {
  const file = uploadFile.raw as File
  if (!file) return

  uploadingFile.value = file
  showUploadDialog.value = true
  uploadProgress.value = 0
  uploadStatus.value = undefined

  try {
    // 步骤1: 生成文件加密密钥并加密整个文件
    uploadProgress.value = 2
    const fileBuffer = await file.arrayBuffer()
    const fileKey = await generateFileKey()
    const { ciphertext, iv } = await encryptFileData(fileKey, fileBuffer)
    uploadProgress.value = 10

    // 步骤2: 对密文进行分块
    const CHUNK_SIZE = 64 * 1024
    const totalChunks = Math.ceil(ciphertext.byteLength / CHUNK_SIZE)
    const encryptedBlob = new Blob([ciphertext])

    // 计算密文 Hash
    uploadProgress.value = 12
    const hash = await sha256(ciphertext)

    // 初始化上传（上传的是密文，大小是密文大小）
    const initResp = await filesAPI.initUpload({
      file_name: `encrypted_${file.name}`,
      original_name: file.name,
      mime_type: file.type || 'application/octet-stream',
      file_size: ciphertext.byteLength,
      chunk_size: CHUNK_SIZE,
      total_chunks: totalChunks,
      sha256_hash: hash,
    })

    const fileId = (initResp.data.data as FileMetadata)?.id
    if (!fileId) throw new Error('Failed to init upload')

    // 保存密钥和 IV，后续下载时需要
    const keyRaw = await exportFileKey(fileKey)
    saveFileKey(fileId, keyRaw, iv)

    // 步骤3: 分块上传密文
    for (let i = 0; i < totalChunks; i++) {
      const start = i * CHUNK_SIZE
      const end = Math.min(start + CHUNK_SIZE, ciphertext.byteLength)
      const chunk = encryptedBlob.slice(start, end)
      const chunkBuffer = await chunk.arrayBuffer()
      const chunkHash = await sha256(chunkBuffer)

      await filesAPI.uploadChunk(fileId, i, chunk, chunkHash)
      uploadProgress.value = 12 + Math.round((i + 1) / totalChunks * 83)
    }

    // 完成上传
    await filesAPI.completeUpload(fileId)
    uploadProgress.value = 100
    uploadStatus.value = 'success'

    ElMessage.success('文件加密上传完成')
    await fetchFiles()
  } catch (err: any) {
    uploadStatus.value = 'exception'
    ElMessage.error(err?.response?.data?.message || '上传失败')
  } finally {
    setTimeout(() => {
      showUploadDialog.value = false
    }, 1500)
  }
}

async function downloadFile(row: FileMetadata, mode: 'plain' | 'encrypted') {
  if (row.status !== 'completed') return
  downloadingFiles.value.add(row.id)
  try {
    const cipherData = await filesAPI.downloadFile(row.id, row.original_name, row.total_chunks)

    if (mode === 'encrypted') {
      // 下载密文：直接保存
      filesAPI.triggerDownload(cipherData, row.original_name + '.enc')
      ElMessage.success('密文下载完成')
    } else {
      // 下载明文：需要解密
      const keyData = loadFileKey(row.id)
      if (!keyData) {
        ElMessage.error('未找到加密密钥，无法解密。可能是在其他设备上传的文件。')
        return
      }
      const fileKey = await importFileKey(keyData.key)
      const plainData = await decryptFileData(fileKey, cipherData, keyData.iv)
      filesAPI.triggerDownload(plainData, row.original_name)
      ElMessage.success('明文下载完成')
    }
  } catch (err: any) {
    ElMessage.error('下载失败: ' + (err?.message || '未知错误'))
  } finally {
    downloadingFiles.value.delete(row.id)
  }
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
  return (bytes / (1024 * 1024 * 1024)).toFixed(1) + ' GB'
}
</script>

<style scoped>
.files-view {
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

.file-name-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}

.file-name-cell .lock-icon {
  color: #16a34a;
  font-size: 14px;
  flex-shrink: 0;
}

.upload-progress {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.encrypt-notice {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  font-size: 13px;
  color: #16a34a;
}
</style>
