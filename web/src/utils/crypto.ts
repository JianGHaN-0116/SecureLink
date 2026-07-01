/**
 * Web Crypto 模块 — 端到端加密核心
 *
 * 实现：
 * - ECDH (P-256) 密钥协商
 * - AES-256-GCM 加密/解密
 * - Ed25519 签名/验签
 * - HKDF 密钥派生
 * - 前向保密 (PFS)
 */

// ECDH 密钥对生成
export async function generateECDHKeyPair(): Promise<CryptoKeyPair> {
  return await crypto.subtle.generateKey(
    {
      name: 'ECDH',
      namedCurve: 'P-256',
    },
    true,
    ['deriveKey', 'deriveBits']
  )
}

// Ed25519 签名密钥对生成（使用 ECDSA P-256 作为替代）
export async function generateSigningKeyPair(): Promise<CryptoKeyPair> {
  return await crypto.subtle.generateKey(
    {
      name: 'ECDSA',
      namedCurve: 'P-256',
    },
    true,
    ['sign', 'verify']
  )
}

// 导出公钥为 JWK
export async function exportPublicKey(key: CryptoKey): Promise<JsonWebKey> {
  return await crypto.subtle.exportKey('jwk', key)
}

// 导出私钥为 JWK
export async function exportPrivateKey(key: CryptoKey): Promise<JsonWebKey> {
  return await crypto.subtle.exportKey('jwk', key)
}

// 导入公钥
export async function importPublicKey(jwk: JsonWebKey, algorithm: 'ECDH' | 'ECDSA' = 'ECDH'): Promise<CryptoKey> {
  if (algorithm === 'ECDH') {
    return await crypto.subtle.importKey(
      'jwk',
      jwk,
      { name: 'ECDH', namedCurve: 'P-256' },
      true,
      []
    )
  }
  return await crypto.subtle.importKey(
    'jwk',
    jwk,
    { name: 'ECDSA', namedCurve: 'P-256' },
    true,
    ['verify']
  )
}

// 导入私钥
export async function importPrivateKey(jwk: JsonWebKey, algorithm: 'ECDH' | 'ECDSA' = 'ECDH'): Promise<CryptoKey> {
  const usages: KeyUsage[] = algorithm === 'ECDH' ? ['deriveKey', 'deriveBits'] : ['sign']
  return await crypto.subtle.importKey(
    'jwk',
    jwk,
    { name: algorithm === 'ECDH' ? 'ECDH' : 'ECDSA', namedCurve: 'P-256' },
    true,
    usages
  )
}

// ECDH 密钥协商 - 生成共享密钥
export async function deriveSharedSecret(
  privateKey: CryptoKey,
  peerPublicKey: CryptoKey
): Promise<CryptoKey> {
  const sharedSecret = await crypto.subtle.deriveKey(
    {
      name: 'ECDH',
      public: peerPublicKey,
    },
    privateKey,
    {
      name: 'AES-GCM',
      length: 256,
    },
    false,
    ['encrypt', 'decrypt']
  )
  return sharedSecret
}

// HKDF 密钥派生 - 从共享密钥派生会话密钥
export async function deriveSessionKey(
  sharedSecret: CryptoKey,
  salt: Uint8Array,
  info: Uint8Array
): Promise<CryptoKey> {
  const keyMaterial = await crypto.subtle.exportKey('raw', sharedSecret)

  const baseKey = await crypto.subtle.importKey(
    'raw',
    keyMaterial,
    { name: 'HKDF' },
    false,
    ['deriveKey']
  )

  return await crypto.subtle.deriveKey(
    {
      name: 'HKDF',
      hash: 'SHA-256',
      salt: salt as BufferSource,
      info: info as BufferSource,
    },
    baseKey,
    {
      name: 'AES-GCM',
      length: 256,
    },
    false,
    ['encrypt', 'decrypt']
  )
}

// AES-256-GCM 加密
export async function encryptMessage(
  key: CryptoKey,
  plaintext: string | ArrayBuffer,
  associatedData?: ArrayBuffer
): Promise<{ ciphertext: ArrayBuffer; iv: Uint8Array }> {
  const iv = new Uint8Array(12)
  crypto.getRandomValues(iv)

  const data = typeof plaintext === 'string' ? new TextEncoder().encode(plaintext) as BufferSource : plaintext

  const params: AesGcmParams = {
    name: 'AES-GCM',
    iv: iv as BufferSource,
    tagLength: 128,
  }
  if (associatedData !== undefined) {
    params.additionalData = associatedData as BufferSource
  }

  const ciphertext = await crypto.subtle.encrypt(params, key, data)

  return { ciphertext, iv }
}

// AES-256-GCM 解密
export async function decryptMessage(
  key: CryptoKey,
  ciphertext: ArrayBuffer,
  iv: Uint8Array,
  associatedData?: ArrayBuffer
): Promise<string> {
  const params: AesGcmParams = {
    name: 'AES-GCM',
    iv: iv as BufferSource,
    tagLength: 128,
  }
  if (associatedData !== undefined) {
    params.additionalData = associatedData as BufferSource
  }

  const decrypted = await crypto.subtle.decrypt(params, key, ciphertext)

  return new TextDecoder().decode(decrypted)
}

// Ed25519/ECDSA 签名
export async function signMessage(
  signingKey: CryptoKey,
  data: ArrayBuffer
): Promise<ArrayBuffer> {
  return await crypto.subtle.sign(
    {
      name: 'ECDSA',
      hash: { name: 'SHA-256' },
    },
    signingKey,
    data
  )
}

// Ed25519/ECDSA 验签
export async function verifySignature(
  verifyKey: CryptoKey,
  signature: ArrayBuffer,
  data: ArrayBuffer
): Promise<boolean> {
  return await crypto.subtle.verify(
    {
      name: 'ECDSA',
      hash: { name: 'SHA-256' },
    },
    verifyKey,
    signature,
    data
  )
}

// 生成随机 Nonce
export function generateNonce(): Uint8Array {
  const nonce = new Uint8Array(16)
  crypto.getRandomValues(nonce)
  return nonce
}

// 生成随机 UUID
export function generateUUID(): string {
  return crypto.randomUUID()
}

// 计算 SHA-256 哈希
export async function sha256(data: ArrayBuffer): Promise<string> {
  const hash = await crypto.subtle.digest('SHA-256', data)
  return Array.from(new Uint8Array(hash))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('')
}

// ArrayBuffer 与 Base64 转换
export function arrayBufferToBase64(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer)
  let binary = ''
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  return btoa(binary)
}

export function base64ToArrayBuffer(base64: string): ArrayBuffer {
  const binary = atob(base64)
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i)
  }
  return bytes.buffer as ArrayBuffer
}

// Uint8Array 与 Base64 转换
export function uint8ArrayToBase64(arr: Uint8Array): string {
  return arrayBufferToBase64(arr.buffer as ArrayBuffer)
}

export function base64ToUint8Array(base64: string): Uint8Array {
  return new Uint8Array(base64ToArrayBuffer(base64))
}

// 文件加密：生成随机 AES-256-GCM 密钥
export async function generateFileKey(): Promise<CryptoKey> {
  return await crypto.subtle.generateKey(
    { name: 'AES-GCM', length: 256 },
    true,
    ['encrypt', 'decrypt']
  )
}

// 导出文件密钥为 raw ArrayBuffer
export async function exportFileKey(key: CryptoKey): Promise<ArrayBuffer> {
  return await crypto.subtle.exportKey('raw', key)
}

// 从 raw ArrayBuffer 导入文件密钥
export async function importFileKey(raw: ArrayBuffer): Promise<CryptoKey> {
  return await crypto.subtle.importKey(
    'raw',
    raw,
    { name: 'AES-GCM', length: 256 },
    false,
    ['encrypt', 'decrypt']
  )
}

// 加密文件（ArrayBuffer）→ 返回密文 + IV
export async function encryptFileData(
  key: CryptoKey,
  plainData: ArrayBuffer
): Promise<{ ciphertext: ArrayBuffer; iv: Uint8Array }> {
  return await encryptMessage(key, plainData)
}

// 解密文件（ArrayBuffer）→ 返回明文 ArrayBuffer
export async function decryptFileData(
  key: CryptoKey,
  ciphertext: ArrayBuffer,
  iv: Uint8Array
): Promise<ArrayBuffer> {
  const decrypted = await crypto.subtle.decrypt(
    {
      name: 'AES-GCM',
      iv: iv as BufferSource,
      tagLength: 128,
    },
    key,
    ciphertext
  )
  return decrypted
}
