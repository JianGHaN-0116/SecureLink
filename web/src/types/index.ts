// 基础类型定义

export interface User {
  id: string
  username: string
  email: string
  public_key: string
  sign_key: string
  role: 'user' | 'admin'
  status: 'active' | 'disabled' | 'locked'
  created_at: string
  updated_at: string
  last_login_at: string
}

export interface Device {
  id: string
  user_id: string
  device_name: string
  device_type: string
  fingerprint: string
  user_agent: string
  ip_address: string
  is_trusted: boolean
  last_seen_at: string
  created_at: string
}

export interface TokenPair {
  access_token: string
  refresh_token: string
  token_type: string
  expires_in: number
}

export interface LoginRequest {
  username: string
  password: string
}

export interface RegisterRequest {
  username: string
  email: string
  password: string
  public_key: string
  sign_key: string
}

export interface Friendship {
  id: string
  user_id: string
  friend_id: string
  status: 'pending' | 'accepted' | 'blocked'
  created_at: string
  updated_at: string
}

export interface Group {
  id: string
  name: string
  owner_id: string
  description: string
  avatar_url: string
  max_members: number
  created_at: string
  updated_at: string
}

export interface GroupMember {
  id: string
  group_id: string
  user_id: string
  role: 'owner' | 'admin' | 'member'
  joined_at: string
}

export interface OfflineMessage {
  id: string
  sender_id: string
  recipient_id: string
  group_id: string | null
  message_type: 'text' | 'file' | 'image' | 'video' | 'audio' | 'system'
  ciphertext: number[]
  signature: number[]
  nonce: number[]
  sequence_number: number
  timestamp: number
  created_at: string
  delivered_at: string | null
}

export interface FileMetadata {
  id: string
  owner_id: string
  file_name: string
  original_name: string
  mime_type: string
  file_size: number
  chunk_size: number
  total_chunks: number
  sha256_hash: string
  storage_path: string
  status: 'uploading' | 'completed' | 'failed'
  uploaded_at: string
  expires_at: string | null
}

export interface AuditLog {
  id: string
  user_id: string
  action: string
  resource: string
  resource_id: string
  ip_address: string
  user_agent: string
  details: string
  created_at: string
}

export interface APIResponse<T = any> {
  code: number
  message: string
  data?: T
  error?: string
}

export interface PageResponse<T = any> {
  code: number
  message: string
  data: T
  total: number
  page: number
  size: number
}

export interface WSMessage {
  type: string
  sender_id?: string
  target_id?: string
  group_id?: string
  payload?: any
  timestamp: number
  nonce?: string
}

export interface CryptoKeys {
  encryptionKeyPair: CryptoKeyPair
  signingKeyPair: CryptoKeyPair
}

export interface ChatKeys {
  sessionKey: CryptoKey
  iv: Uint8Array
}
