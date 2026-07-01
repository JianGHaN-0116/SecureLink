<template>
  <div class="register-container">
    <div class="register-card">
      <div class="register-header">
        <h1>创建 SecureLink 账号</h1>
        <p>您的密钥将在浏览器端生成，服务器永不接触私钥</p>
      </div>
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-position="top"
        @keyup.enter="handleRegister"
      >
        <el-form-item label="用户名" prop="username">
          <el-input v-model="form.username" placeholder="3-64位字符" size="large" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="form.email" placeholder="请输入邮箱" size="large" />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input
            v-model="form.password"
            type="password"
            placeholder="至少8位字符"
            show-password
            size="large"
          />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword">
          <el-input
            v-model="form.confirmPassword"
            type="password"
            placeholder="请再次输入密码"
            show-password
            size="large"
          />
        </el-form-item>
        <el-form-item>
          <el-button
            type="primary"
            size="large"
            :loading="loading"
            @click="handleRegister"
            style="width: 100%"
          >
            <el-icon><Key /></el-icon>
            生成密钥并注册
          </el-button>
        </el-form-item>
      </el-form>
      <div class="register-footer">
        <span>已有账号？</span>
        <router-link to="/login">立即登录</router-link>
      </div>
      <div class="key-notice">
        <el-icon><WarningFilled /></el-icon>
        <span>注册时将在浏览器生成加密密钥对，请妥善保管您的设备。</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { Key, WarningFilled } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElMessage } from 'element-plus'
import { generateECDHKeyPair, generateSigningKeyPair, exportPublicKey } from '@/utils/crypto'

const router = useRouter()
const authStore = useAuthStore()

const formRef = ref<FormInstance>()
const loading = ref(false)

const form = reactive({
  username: '',
  email: '',
  password: '',
  confirmPassword: '',
})

const validateConfirmPassword = (_rule: any, value: string, callback: Function) => {
  if (value !== form.password) {
    callback(new Error('两次密码不一致'))
  } else {
    callback()
  }
}

const rules: FormRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 64, message: '用户名长度3-64位', trigger: 'blur' },
  ],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入有效的邮箱地址', trigger: 'blur' },
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 8, message: '密码至少8位', trigger: 'blur' },
  ],
  confirmPassword: [
    { required: true, message: '请确认密码', trigger: 'blur' },
    { validator: validateConfirmPassword, trigger: 'blur' },
  ],
}

async function handleRegister() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    // 在浏览器端生成密钥对
    ElMessage.info('正在生成加密密钥...')

    const encKeyPair = await generateECDHKeyPair()
    const signKeyPair = await generateSigningKeyPair()

    const publicKey = JSON.stringify(await exportPublicKey(encKeyPair.publicKey))
    const signKey = JSON.stringify(await exportPublicKey(signKeyPair.publicKey))

    // 存储私钥（生产环境应加密存储）
    const encPrivateJWK = await crypto.subtle.exportKey('jwk', encKeyPair.privateKey)
    const signPrivateJWK = await crypto.subtle.exportKey('jwk', signKeyPair.privateKey)
    localStorage.setItem('enc_private_key', JSON.stringify(encPrivateJWK))
    localStorage.setItem('sign_private_key', JSON.stringify(signPrivateJWK))

    await authStore.register({
      username: form.username,
      email: form.email,
      password: form.password,
      public_key: publicKey,
      sign_key: signKey,
    })

    ElMessage.success('注册成功，密钥已生成')
    router.push('/')
  } catch (err: any) {
    const msg = err?.response?.data?.message || '注册失败'
    ElMessage.error(msg)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.register-container {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.register-card {
  width: 460px;
  padding: 40px;
  background: #fff;
  border-radius: 16px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.15);
}

.register-header {
  text-align: center;
  margin-bottom: 28px;
}

.register-header h1 {
  font-size: 24px;
  color: #1a73e8;
  margin-bottom: 8px;
}

.register-header p {
  font-size: 13px;
  color: #999;
}

.register-footer {
  text-align: center;
  margin-top: 12px;
  font-size: 14px;
  color: #666;
}

.register-footer a {
  color: #1a73e8;
  text-decoration: none;
  margin-left: 4px;
}

.key-notice {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin-top: 20px;
  padding: 12px;
  background: #fffbeb;
  border-radius: 8px;
  font-size: 12px;
  color: #d97706;
}
</style>
