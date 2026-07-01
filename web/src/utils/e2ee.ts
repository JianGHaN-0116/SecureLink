/**
 * E2EE 管理器 — 端到端加密会话管理
 *
 * 负责：
 * - 从 localStorage 加载当前用户私钥
 * - 从好友数据中获取对方公钥
 * - ECDH 密钥协商 → AES-256-GCM 会话密钥
 * - 会话密钥缓存（避免每次加密都重新派生）
 * - 消息加密/解密
 * - 消息签名/验签（ECDSA P-256 + SHA-256）
 */
import {
  importPublicKey,
  importPrivateKey,
  deriveSharedSecret,
  encryptMessage as aesEncrypt,
  decryptMessage as aesDecrypt,
  generateNonce,
  signMessage,
  verifySignature,
  uint8ArrayToBase64,
  base64ToUint8Array,
  arrayBufferToBase64,
  base64ToArrayBuffer,
} from './crypto'

// 会话密钥缓存：peerUserId -> { key, publicKeyJWK }
const sessionKeyCache = new Map<string, { key: CryptoKey; publicKeyJWK: string }>()

// 当前用户私钥缓存
let myPrivateKey: CryptoKey | null = null
let mySigningKey: CryptoKey | null = null

/**
 * 加载当前用户的 ECDH 私钥（从 localStorage）
 */
export async function loadMyPrivateKey(): Promise<CryptoKey | null> {
  if (myPrivateKey) return myPrivateKey

  const stored = localStorage.getItem('enc_private_key')
  if (!stored) return null

  try {
    const jwk = JSON.parse(stored)
    myPrivateKey = await importPrivateKey(jwk, 'ECDH')
    return myPrivateKey
  } catch {
    console.error('E2EE: failed to load private key')
    return null
  }
}

/**
 * 加载当前用户的签名私钥（从 localStorage）
 */
export async function loadMySigningKey(): Promise<CryptoKey | null> {
  if (mySigningKey) return mySigningKey

  const stored = localStorage.getItem('sign_private_key')
  if (!stored) return null

  try {
    const jwk = JSON.parse(stored)
    mySigningKey = await importPrivateKey(jwk, 'ECDSA')
    return mySigningKey
  } catch {
    console.error('E2EE: failed to load signing key')
    return null
  }
}

/**
 * 获取或派生与指定用户的会话密钥
 * @param peerPublicKeyJWK 对方的 ECDH 公钥（JWK 字符串）
 * @param peerUserId 对方用户 ID（用于缓存）
 */
export async function getSessionKey(peerPublicKeyJWK: string, peerUserId: string): Promise<CryptoKey | null> {
  // 检查缓存，如果公钥变更则使缓存失效
  const cached = sessionKeyCache.get(peerUserId)
  if (cached && cached.publicKeyJWK === peerPublicKeyJWK) return cached.key

  // 公钥变更了，清除旧缓存
  if (cached) {
    sessionKeyCache.delete(peerUserId)
  }

  const myPriv = await loadMyPrivateKey()
  if (!myPriv) {
    console.error('E2EE: no local private key')
    return null
  }

  try {
    const peerJWK = JSON.parse(peerPublicKeyJWK)
    const peerPub = await importPublicKey(peerJWK, 'ECDH')
    const sessionKey = await deriveSharedSecret(myPriv, peerPub)
    sessionKeyCache.set(peerUserId, { key: sessionKey, publicKeyJWK: peerPublicKeyJWK })
    return sessionKey
  } catch (err) {
    console.error('E2EE: failed to derive session key:', err)
    return null
  }
}

/**
 * 加密消息给指定用户
 * @param peerUserId 对方用户 ID
 * @param peerPublicKeyJWK 对方公钥（JWK JSON 字符串）
 * @param plaintext 明文
 * @returns { ciphertext: base64, iv: base64, nonce: base64 } 或 null
 */
export async function encryptForPeer(
  peerUserId: string,
  peerPublicKeyJWK: string,
  plaintext: string
): Promise<{ ciphertext: string; iv: string; nonce: string } | null> {
  const sessionKey = await getSessionKey(peerPublicKeyJWK, peerUserId)
  if (!sessionKey) return null

  try {
    const nonce = generateNonce()
    const { ciphertext, iv } = await aesEncrypt(sessionKey, plaintext)

    return {
      ciphertext: arrayBufferToBase64(ciphertext),
      iv: uint8ArrayToBase64(iv),
      nonce: uint8ArrayToBase64(nonce),
    }
  } catch (err) {
    console.error('E2EE: encryption failed:', err)
    return null
  }
}

/**
 * 解密来自指定用户的消息
 * @param peerUserId 对方用户 ID
 * @param peerPublicKeyJWK 对方公钥（JWK JSON 字符串）
 * @param ciphertextBase64 密文（base64）
 * @param ivBase64 IV（base64）
 * @returns 明文 或 null
 */
export async function decryptFromPeer(
  peerUserId: string,
  peerPublicKeyJWK: string,
  ciphertextBase64: string,
  ivBase64: string
): Promise<string | null> {
  const sessionKey = await getSessionKey(peerPublicKeyJWK, peerUserId)
  if (!sessionKey) return null

  try {
    const ciphertext = base64ToArrayBuffer(ciphertextBase64)
    const iv = base64ToUint8Array(ivBase64)
    return await aesDecrypt(sessionKey, ciphertext, iv)
  } catch (err) {
    console.error('E2EE: decryption failed:', err)
    return null
  }
}

/**
 * 清除缓存的会话密钥（切换用户或登出时调用）
 * @param peerUserId 可选，不传则清除全部
 */
export function clearSessionKeys(peerUserId?: string) {
  if (peerUserId) {
    sessionKeyCache.delete(peerUserId)
  } else {
    sessionKeyCache.clear()
    myPrivateKey = null
    mySigningKey = null
  }
}

/**
 * 检查是否具备加密条件（本地有私钥、对方有公钥）
 */
export async function canEncrypt(): Promise<boolean> {
  const key = await loadMyPrivateKey()
  return key !== null
}

/**
 * 对方是否有公钥
 */
export function peerHasPublicKey(peerPublicKey: string | undefined): boolean {
  return !!peerPublicKey && peerPublicKey.length > 10
}

/**
 * 对消息进行数字签名（ECDSA P-256 + SHA-256）
 * @param plaintext 明文内容
 * @returns base64 编码的签名，或 null
 */
export async function signForPeer(plaintext: string): Promise<string | null> {
  const signingKey = await loadMySigningKey()
  if (!signingKey) {
    console.error('E2EE: no signing key for signature')
    return null
  }

  try {
    const data = new TextEncoder().encode(plaintext)
    const signature = await signMessage(signingKey, data.buffer as ArrayBuffer)
    return arrayBufferToBase64(signature)
  } catch (err) {
    console.error('E2EE: signing failed:', err)
    return null
  }
}

/**
 * 验证对方的数字签名
 * @param peerSignKeyJWK 对方的 ECDSA 公钥（JWK JSON 字符串）
 * @param plaintext 解密后的明文
 * @param signatureBase64 base64 编码的签名
 * @returns 签名是否有效
 */
export async function verifyFromPeer(
  peerSignKeyJWK: string,
  plaintext: string,
  signatureBase64: string
): Promise<boolean> {
  try {
    const peerJWK = JSON.parse(peerSignKeyJWK)
    const verifyKey = await importPublicKey(peerJWK, 'ECDSA')
    const data = new TextEncoder().encode(plaintext)
    const signature = base64ToArrayBuffer(signatureBase64)
    return await verifySignature(verifyKey, signature, data.buffer as ArrayBuffer)
  } catch (err) {
    console.error('E2EE: signature verification failed:', err)
    return false
  }
}
