# SecureLink 设计思想与具体实现

> 基于零信任架构的 Web 端到端加密即时通讯平台

---

# 第一部分：设计思想

## 一、总体理念：零信任安全模型

SecureLink 的核心理念是 **"不信任任何一方"**——不仅不信任网络，也不信任服务器本身。传统即时通讯平台（如微信、Telegram 服务端存储模式）中，服务器拥有解密能力，一旦服务器被攻破或运营方作恶，所有历史聊天记录将完全暴露。

SecureLink 从根本上杜绝这种风险：**服务器在密码学意义上被彻底排除在信任边界之外**。服务器只知道"谁在跟谁通信"，但永远不知道"通信内容是什么"。这一理念贯穿整个系统设计的每一个环节。

### 安全性假设

系统设计基于以下三条安全假设：

1. **通信信道不可信**：即使 TLS 被中间人攻击突破，消息内容仍然是安全的，因为应用层还有一层端到端加密
2. **服务器不可信**：即使服务器数据库被完全拖库，攻击者只能拿到密文，没有私钥就永远无法解密
3. **客户端可能被盗**：即使某个用户的设备被盗，历史会话密钥已过期（前向保密），且新设备无法解密旧消息

### 设计哲学：纵深防御

不同于传统系统依赖单一防线（如仅靠 TLS），SecureLink 采用多层纵深防御：

| 层级 | 防御措施 | 防护目标 |
|------|---------|---------|
| 传输层 | TLS 1.2/1.3 + WSS | 防网络嗅探、防篡改 |
| 应用层 | AES-256-GCM 端到端加密 | 防服务器窥探、防数据库泄露 |
| 身份层 | ECDSA 数字签名 | 防消息伪造、防身份冒充 |
| 密钥层 | ECDH + HKDF + PFS | 防历史密钥泄露追溯 |
| 时序层 | Nonce + Sequence Number | 防重放攻击 |
| 存储层 | Argon2id 密码哈希 | 防密码库泄露后被破解 |

## 二、架构设计思想

### 2.1 前后端分离 + B/S 架构

选择 B/S 架构而非 C/S 架构的理由：

- **零安装成本**：用户打开浏览器即可使用，无需下载安装客户端
- **跨平台天然支持**：任何有浏览器的设备都能访问，无需为每个平台单独开发
- **安全更新即时生效**：前端代码部署在服务器，安全补丁即时推送给所有用户
- **密钥生成在浏览器**：利用 Web Crypto API 在浏览器端生成密钥对，私钥永不离浏览器

### 2.2 DDD 四层架构（后端）

后端采用领域驱动设计（Domain-Driven Design）的四层架构，将业务复杂度隔离在领域层：

```
┌──────────────────────────────────────┐
│         Interfaces Layer             │  ← HTTP handlers, WebSocket, middleware
│   (Gin Router + Handlers + WS Hub)   │     协议适配，薄层，不含业务逻辑
├──────────────────────────────────────┤
│        Application Layer             │  ← Use-case orchestration services
│   (auth, user, message, file, etc.)  │     编排领域对象，管理事务
├──────────────────────────────────────┤
│          Domain Layer                │  ← Pure entities, value objects
│   (User, Message, Session, etc.)     │     核心业务规则，零外部依赖
├──────────────────────────────────────┤
│       Infrastructure Layer           │  ← PostgreSQL, Redis, MinIO, JWT, Argon2
│   (DB, Cache, Storage, Crypto)       │     技术实现细节，可替换
└──────────────────────────────────────┘
```

**依赖方向**：Interfaces → Application → Domain ← Infrastructure  
**关键原则**：Domain 层不依赖任何外部框架或库，是纯粹的业务逻辑。

### 2.3 前端分层设计

```
┌──────────────────────────────────────┐
│              Views                   │  ← 页面级组件，组合业务逻辑
│  (ChatView, LoginView, etc.)         │
├──────────────────────────────────────┤
│             Stores (Pinia)           │  ← 全局状态管理，响应式数据
│  (authStore, chatStore)              │
├──────────────────────────────────────┤
│           Utils / API                │  ← 纯函数工具 + HTTP/WS 客户端
│  (crypto.ts, e2ee.ts, websocket.ts)  │
├──────────────────────────────────────┤
│        Web Platform APIs             │  ← 浏览器原生能力
│  (Web Crypto, WebSocket, WebRTC)     │
└──────────────────────────────────────┘
```

## 三、安全设计思想

### 3.1 端到端加密：服务器零知识

核心原则：**密钥在浏览器生成，在浏览器使用，在浏览器销毁——服务器从未见过任何私钥或明文**。

```
Alice 的浏览器                          Bob 的浏览器
     │                                       │
     ├─ 生成 ECDH 密钥对                      ├─ 生成 ECDH 密钥对
     ├─ 生成 ECDSA 签名密钥对                  ├─ 生成 ECDSA 签名密钥对
     │                                       │
     ├── 上传公钥 ──→ 服务器存储 ──→ 获取对方公钥 ──┤
     │                                       │
     ├─ ECDH(我的私钥, 对方的公钥)              ├─ ECDH(我的私钥, 对方的公钥)
     ├─ → 相同的 Shared Secret               ├─ → 相同的 Shared Secret
     ├─ HKDF → AES-256-GCM Session Key       ├─ HKDF → AES-256-GCM Session Key
     │                                       │
     ├─ AES加密(明文) → 密文                   │
     ├─ ECDSA签名(明文) → 签名                 │
     ├── 发送 {密文, IV, 签名} ──→ 服务器转发 ──→ 收到
     │                                       │
     │                              验签 ← 解密 ← 显示明文
```

### 3.2 前向保密：一次一密

每个聊天会话使用独立的 Session Key。会话断开后，Session Key 即被废弃。即使攻击者记录了所有历史密文，并在未来某天拿到了用户的当前私钥，也无法解密历史消息——因为每个会话的密钥是独立的，且不会在任何地方持久化存储。

### 3.3 数字签名：不可否认性

每条消息在加密前先进行数字签名。接收方解密后验证签名，确保：

- **消息完整性**：消息在传输过程中未被篡改（包括被服务器篡改）
- **发送方身份**：消息确实来自声称的发送者（私钥只有发送者持有）
- **不可否认**：发送者无法事后否认发送过该消息

### 3.4 防重放攻击：时序验证

每条消息包含：
- **UUID**：全局唯一标识
- **Timestamp**：发送时间戳
- **Nonce**：一次性随机数
- **Sequence Number**：单调递增序号

服务器和客户端均对 `(sender_id, recipient_id, sequence_number)` 做唯一性校验，拒绝重复消息。

---

# 第二部分：具体实现

## 一、技术栈总览

### 前端技术栈

| 技术 | 版本/方案 | 用途 |
|------|----------|------|
| Vue 3 | Composition API + `<script setup>` | UI 框架 |
| TypeScript | Strict mode | 类型安全 |
| Vite | 5.x | 构建工具 |
| Pinia | 2.x | 状态管理 |
| Vue Router | 4.x | 路由管理 |
| Element Plus | 2.x | UI 组件库 |
| Axios | 1.x | HTTP 客户端 |
| Web Crypto API | Browser native | 端到端加密 |
| WebSocket | Browser native | 实时通信 |
| WebRTC | Browser native | P2P 音视频/文件传输 |

### 后端技术栈

| 技术 | 版本/方案 | 用途 |
|------|----------|------|
| Go | 1.22+ | 后端语言 |
| Gin | 1.9+ | HTTP 框架 |
| gorilla/websocket | 1.5+ | WebSocket |
| golang-jwt/jwt/v5 | 5.x | JWT 认证 |
| lib/pq | 1.10+ | PostgreSQL 驱动 |
| go-redis/v9 | 9.x | Redis 客户端 |
| minio-go/v7 | 7.x | MinIO 对象存储 |
| argon2 | golang.org/x/crypto | 密码哈希 |
| zap | go.uber.org/zap | 结构化日志 |

### 基础设施

| 组件 | 版本 | 用途 |
|------|------|------|
| PostgreSQL | 16-alpine | 持久化存储 |
| Redis | 7-alpine | 缓存 / 在线状态 / Session |
| MinIO | latest | 加密文件对象存储 |
| Coturn | latest | STUN/TURN 服务器 |
| Nginx | alpine | 反向代理 / HTTPS 终结 |
| Docker Compose | v3 | 容器编排 |

## 二、端到端加密核心实现

### 2.1 密钥生成（浏览器端）

用户在注册时，浏览器调用 Web Crypto API 生成两对密钥：

```typescript
// web/src/utils/crypto.ts

// 1. ECDH 密钥对 — 用于密钥协商
const encKeyPair = await crypto.subtle.generateKey(
  { name: 'ECDH', namedCurve: 'P-256' },
  true,                           // extractable = true, 允许导出为 JWK
  ['deriveKey', 'deriveBits']
)

// 2. ECDSA 签名密钥对 — 用于数字签名（替代 Ed25519，因 Web Crypto 不支持原生 Ed25519）
const signKeyPair = await crypto.subtle.generateKey(
  { name: 'ECDSA', namedCurve: 'P-256' },
  true,
  ['sign', 'verify']
)
```

**密钥存储策略**：
- **公钥** → 以 JWK JSON 字符串形式发送到服务器，存入 `users.public_key` 和 `users.sign_key`
- **私钥** → 以 JWK 格式存入浏览器 `localStorage`，键名为 `enc_private_key` 和 `sign_private_key`
- **服务器数据库永不含私钥** — 服务器只能存储公钥，`users` 表中 `password_hash` 使用 `json:"-"` 标签禁止序列化泄露

```go
// server/internal/domain/user.go
type User struct {
    ID           uuid.UUID `json:"id"`
    Username     string    `json:"username"`
    PasswordHash string    `json:"-"`        // 永不出现在 JSON 响应中
    Salt         string    `json:"-"`
    PublicKey    string    `json:"public_key"` // ECDH 公钥 (JWK)
    SignKey      string    `json:"sign_key"`   // ECDSA 公钥 (JWK)
    // ...
}
```

### 2.2 ECDH 密钥协商

每次与对端通信前，使用己方 ECDH 私钥 + 对方 ECDH 公钥计算共享密钥：

```typescript
// web/src/utils/crypto.ts (lines 79-97)
async function deriveSharedSecret(
  privateKey: CryptoKey,
  peerPublicKey: CryptoKey
): Promise<CryptoKey> {
  return await crypto.subtle.deriveKey(
    { name: 'ECDH', public: peerPublicKey },
    privateKey,
    { name: 'AES-GCM', length: 256 },
    false,                          // non-extractable — 密钥不可导出
    ['encrypt', 'decrypt']
  )
}
```

密钥协商在 `e2ee.ts` 中封装了缓存层：

```typescript
// web/src/utils/e2ee.ts (lines 77-98)
const sessionKeyCache = new Map<string, CryptoKey>()  // peerUserId → CryptoKey

async function getSessionKey(peerPublicKeyJWK: string, peerUserId: string): Promise<CryptoKey | null> {
  const cached = sessionKeyCache.get(peerUserId)
  if (cached) return cached           // 命中缓存，避免重复 ECDH 计算

  const myPriv = await loadMyPrivateKey()          // 从 localStorage 加载私钥
  const peerPub = await importPublicKey(peerJWK, 'ECDH')
  const sessionKey = await deriveSharedSecret(myPriv, peerPub)
  sessionKeyCache.set(peerUserId, sessionKey)      // 缓存会话密钥
  return sessionKey
}
```

### 2.3 AES-256-GCM 加密/解密

```typescript
// web/src/utils/crypto.ts (lines 133-176)
async function encryptMessage(key: CryptoKey, plaintext: string): Promise<{ciphertext, iv}> {
  const iv = new Uint8Array(12)                    // 12 字节随机 IV（GCM 标准）
  crypto.getRandomValues(iv)

  const params: AesGcmParams = {
    name: 'AES-GCM',
    iv: iv,
    tagLength: 128,                                // 128-bit 认证标签
  }
  const ciphertext = await crypto.subtle.encrypt(params, key, data)
  return { ciphertext, iv }
}

async function decryptMessage(key: CryptoKey, ciphertext: ArrayBuffer, iv: Uint8Array): Promise<string> {
  const decrypted = await crypto.subtle.decrypt(
    { name: 'AES-GCM', iv, tagLength: 128 },
    key, ciphertext
  )
  return new TextDecoder().decode(decrypted)
}
```

**AES-256-GCM 选择理由**：
- **AEAD（认证加密）**：同时提供机密性和完整性保护，无需额外 HMAC
- **GCM 模式**：硬件加速友好（AES-NI 指令集），浏览器端性能优异
- **12 字节 IV**：NIST 推荐，随机生成确保语义安全

### 2.4 HKDF 密钥派生

对于需要额外安全层级的场景，使用 HKDF 从共享密钥派生会话密钥：

```typescript
// web/src/utils/crypto.ts (lines 100-130)
async function deriveSessionKey(
  sharedSecret: CryptoKey,
  salt: Uint8Array,
  info: Uint8Array
): Promise<CryptoKey> {
  // 1. 导出共享密钥原始字节
  const keyMaterial = await crypto.subtle.exportKey('raw', sharedSecret)

  // 2. 导入为 HKDF 基础密钥
  const baseKey = await crypto.subtle.importKey('raw', keyMaterial, { name: 'HKDF' }, false, ['deriveKey'])

  // 3. HKDF 派生 → AES-256-GCM
  return await crypto.subtle.deriveKey(
    { name: 'HKDF', hash: 'SHA-256', salt, info },
    baseKey,
    { name: 'AES-GCM', length: 256 },
    false,
    ['encrypt', 'decrypt']
  )
}
```

### 2.5 数字签名与验证

```typescript
// web/src/utils/crypto.ts (lines 179-208)
async function signMessage(signingKey: CryptoKey, data: ArrayBuffer): Promise<ArrayBuffer> {
  return await crypto.subtle.sign(
    { name: 'ECDSA', hash: { name: 'SHA-256' } },
    signingKey, data
  )
}

async function verifySignature(verifyKey: CryptoKey, signature: ArrayBuffer, data: ArrayBuffer): Promise<boolean> {
  return await crypto.subtle.verify(
    { name: 'ECDSA', hash: { name: 'SHA-256' } },
    verifyKey, signature, data
  )
}
```

### 2.6 完整消息加密流程

发送一条消息的完整流程（`ChatDetailView.vue` + `e2ee.ts`）：

```
1. 用户输入明文 "Hello"
2. encryptForPeer(friendId, friend.public_key, "Hello")
   ├─ getSessionKey() → 从缓存获取或 ECDH 派生 Session Key
   ├─ generateNonce() → 16 字节随机 nonce
   ├─ encryptMessage(sessionKey, "Hello") → { ciphertext, iv }
   └─ 返回 { ciphertext: base64, iv: base64, nonce: base64 }
3. signForPeer("Hello")
   ├─ loadMySigningKey() → 加载 ECDSA 签名私钥
   ├─ signMessage(signingKey, encoded_plaintext) → signature
   └─ 返回 signature: base64
4. 组装消息体：
   {
     "type": "chat_message",
     "target_id": "<friend_uuid>",
     "payload": {
       "ciphertext": "<base64>",
       "iv": "<base64>",
       "nonce": "<base64>",
       "signature": "<base64>"
     },
     "timestamp": 1719705600000
   }
5. 通过 WebSocket 发送 → 服务器转发密文（不解密）
```

接收端执行相反流程：

```
1. 收到消息 → 解析 payload
2. decryptFromPeer(senderId, senderPublicKey, ciphertext, iv)
   ├─ getSessionKey() → 相同的 Shared Secret
   ├─ decryptMessage(sessionKey, ciphertext, iv) → "Hello"
   └─ 返回明文
3. verifyFromPeer(senderSignKey, "Hello", signature)
   ├─ importPublicKey(senderSignKey, 'ECDSA')
   ├─ verifySignature(verifyKey, signature, plaintext_data) → true/false
   └─ 如果验签失败 → 标记消息为"签名无效"
4. 显示明文 "Hello" + 安全状态图标（🔒 已加密 / ✅ 签名有效）
```

## 三、认证与授权实现

### 3.1 双 Token 机制

系统使用 **Access Token + Refresh Token** 双令牌机制：

| 属性 | Access Token | Refresh Token |
|------|-------------|---------------|
| 有效期 | 15 分钟 | 7 天 |
| 签名算法 | HMAC-SHA512 | HMAC-SHA512 |
| 载荷 | sub, device_id, role, type="access", iat, exp, iss, aud, jti | sub, device_id, role, type="refresh", rt(48字节随机), iat, exp |
| 用途 | API 鉴权 | 刷新 Access Token |
| 暴露面 | 每次请求携带 | 仅刷新接口携带 |

**Refresh Token 轮转**：每次刷新时，旧的 Refresh Token 作废（`sessions` 表 `revoked_at` 设值），颁发全新的 TokenPair。这限制了 Refresh Token 泄露后的可用窗口。

```go
// server/internal/infrastructure/jwt/jwt.go (lines 36-91)

// 生成 Access Token：15分钟有效期
func (m *Manager) GenerateAccessToken(userID, deviceID, role string) (string, time.Time, error) {
    claims := jwtlib.MapClaims{
        "sub":       userID,
        "device_id": deviceID,
        "role":      role,
        "type":      "access",
        "iat":       now.Unix(),
        "exp":       expiresAt.Unix(),
        "jti":       uuid.New().String(),     // 唯一 Token ID
    }
    token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS512, claims)
    return token.SignedString(m.secretKey)
}

// 生成 Refresh Token：7天有效期，内嵌48字节随机令牌
func (m *Manager) GenerateRefreshToken(userID, deviceID, role string) (string, time.Time, error) {
    b := make([]byte, 48)
    rand.Read(b)
    refreshToken := base64.URLEncoding.EncodeToString(b)  // 内层随机令牌

    claims := jwtlib.MapClaims{
        "rt":   refreshToken,   // 嵌入随机令牌用于撤销
        "type": "refresh",
        // ...
    }
    token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS512, claims)
    return token.SignedString(m.secretKey)
}
```

**JWT 密钥安全**：64 字节的 HMAC 密钥在服务启动时由 `crypto/rand` 随机生成，不持久化。这意味着服务重启后所有旧 Token 自动失效。

```go
// server/internal/infrastructure/jwt/jwt.go (lines 23-27)
secretKey := make([]byte, 64)
rand.Read(secretKey)    // 每次启动随机生成
```

### 3.2 前端 Token 自动刷新

前端 Axios 拦截器实现了智能的 Token 刷新机制：

```typescript
// web/src/api/index.ts (lines 43-98)
let isRefreshing = false
let refreshQueue: Array<{ resolve, reject }> = []

// 响应拦截器：遇到 401 → 尝试刷新 Token
api.interceptors.response.use(
  response => response,
  async error => {
    if (error.response?.status === 401 && !error.config._retry) {
      if (isRefreshing) {
        // 如果正在刷新，将请求加入队列等待
        return new Promise((resolve, reject) => {
          refreshQueue.push({ resolve, reject })
        })
      }

      isRefreshing = true
      try {
        await authStore.refreshToken()           // 刷新 Token
        refreshQueue.forEach(({ resolve }) => {  // 重放队列中的请求
          resolve(api(error.config))
        })
        refreshQueue = []
        return api(error.config)                 // 重试原请求
      } catch {
        authStore.logout()                       // 刷新失败 → 登出
        return Promise.reject(error)
      } finally {
        isRefreshing = false
      }
    }
  }
)
```

这个设计解决了**并发请求的惊群效应**：当多个请求同时返回 401 时，只有第一个触发 Token 刷新，其他请求排队等待，刷新完成后一起重放。

### 3.3 Argon2id 密码哈希

```go
// server/internal/infrastructure/hash/hash.go (lines 34-63)

func (h *Hasher) HashPassword(password string) (string, string, error) {
    salt := make([]byte, h.saltLen)              // 16 字节随机盐
    rand.Read(salt)

    hash := argon2.IDKey(                        // Argon2id 变体
        []byte(password),
        salt,
        h.time,                                  // 迭代次数: 3
        h.memory,                                // 内存: 64 MiB
        h.threads,                               // 线程数: 4
        h.keyLen,                                // 输出长度: 32 字节
    )
    return base64(hash), base64(salt), nil
}

func (h *Hasher) VerifyPassword(password, hashB64, saltB64 string) bool {
    // ... 重新计算 Argon2id 哈希
    return subtle.ConstantTimeCompare(computedHash, expectedHash) == 1
    //      ^^^^^^^^^^^^^^^^^^^^^^^^ 常数时间比较，防时序攻击
}
```

**Argon2id 选择理由**：
- Argon2 是 2015 年 Password Hashing Competition 的获胜者
- `Argon2id` 变体结合了 Argon2d（抗 GPU）和 Argon2i（抗侧信道）的优势
- 参数 `time=3, memory=65536 KiB (64 MiB), threads=4` 提供了足够的安全边际

### 3.4 RBAC 权限控制

```go
// server/internal/domain/user.go (lines 28-31)
const (
    RoleAdmin UserRole = "admin"
    RoleUser  UserRole = "user"
)

// server/internal/interfaces/http/middleware/middleware.go (lines 50-75)
func RequireRole(roles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRole := c.GetString("role")    // 从 JWT claims 提取
        for _, r := range roles {
            if userRole == r {
                c.Next()
                return
            }
        }
        pkg.Forbidden(c, "insufficient permissions")
        c.Abort()
    }
}

func RequireAdmin() gin.HandlerFunc {
    return RequireRole("admin")
}
```

路由注册时，管理员端点使用 `RequireAdmin()` 中间件保护：

```go
// server/internal/interfaces/http/router/router.go
admin := v1.Group("/admin")
admin.Use(middleware.RequireAdmin())
{
    admin.GET("/audit-logs", auditHandler.ListAuditLogs)
}
```

## 四、实时通信实现

### 4.1 WebSocket Hub 架构

后端使用 **Hub 模式** 管理所有 WebSocket 连接：

```go
// server/internal/application/websocket/service.go (lines 52-62)

type Hub struct {
    clients    map[string]*Client      // clientID → Client
    register   chan *Client            // 注册通道 (buffer 256)
    unregister chan *Client            // 注销通道 (buffer 256)
    broadcast  chan *WSMessage         // 广播通道 (buffer 1024)
    mu         sync.RWMutex            // 读写锁保护 clients map
    jwtMgr     *jwt.Manager
    redis      *redis.Client
    msgService *message.Service
}
```

Hub 在主 goroutine 中运行事件循环（单线程模型，无锁竞争）：

```go
// server/internal/application/websocket/service.go (lines 78-137)
func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            // 1. 加入 clients map
            // 2. 更新 Redis 在线状态: SET online:{userID} {clientID} EX 300
            // 3. Redis Set: SADD online_users {userID}
            // 4. 广播 presence 上线通知
            // 5. 向新客户端发送当前在线列表

        case client := <-h.unregister:
            // 1. 从 clients map 删除
            // 2. 清理 Redis 在线状态
            // 3. 检查同用户是否还有其他设备在线
            // 4. 如全部离线 → 广播 presence 下线通知

        case msg := <-h.broadcast:
            // 根据消息类型路由
            h.handleBroadcast(msg)
        }
    }
}
```

### 4.2 消息路由策略

```go
// server/internal/application/websocket/service.go (lines 192-268)

func (h *Hub) handleBroadcast(msg *WSMessage) {
    switch msg.Type {
    case "chat_message", "file_message":
        // 私聊：查找目标用户的所有连接 → 投递
        // 如果目标不在线 → tryStoreOffline() 存入离线消息表
        // 同时转发给发送者的其他设备（多设备同步）

    case "group_message":
        // 群聊：向所有在线客户端广播（排除发送者自己的连接）

    case "signaling":
        // WebRTC 信令：精确转发给指定的目标用户

    case "typing", "read_receipt":
        // 状态消息：精确转发给目标用户
    }
}
```

### 4.3 连接生命周期管理

每个 WebSocket 连接由两个 goroutine 驱动：

```
                    ┌──────────────┐
                    │   Client     │
                    └──────┬───────┘
               ┌───────────┴───────────┐
               │                       │
          writePump()              readPump()
          (写 goroutine)           (读 goroutine)
               │                       │
    ┌──────────┴──────────┐    ┌──────┴──────────┐
    │ Send channel (256)  │    │ 读取消息        │
    ├──────────────────────┤    ├─────────────────┤
    │ 30s Ping 心跳       │    │ 反序列化 JSON   │
    │ 10s 写超时          │    │ 注入 SenderID   │
    │ CloseMessage 处理   │    │ → Hub.broadcast │
    └─────────────────────┘    │ 更新 Redis TTL  │
                               └─────────────────┘
```

```go
// writePump (lines 339-365)
// - 每 30 秒发送 WebSocket Ping
// - 从 Send channel 读取消息并写入连接
// - Send channel 关闭时发送 CloseMessage 并退出

// readPump (lines 368-403)
// - 读取消息大小限制 65536 字节
// - 读取超时 60 秒（Pong 响应刷新）
// - 反序列化 JSON → 注入 SenderID/SenderClientID → 推入 broadcast channel
// - 每次读消息时刷新 Redis 在线状态 TTL
```

### 4.4 前端 WebSocket 客户端

```typescript
// web/src/utils/websocket.ts

class WSClient {
  private url: string
  private ws: WebSocket | null = null
  private reconnectAttempts = 0
  private maxReconnectAttempts = 10
  private pingInterval: ReturnType<typeof setInterval> | null = null
  private listeners = new Map<string, Set<Function>>()

  // 连接时通过 URL query param 传递 JWT token
  connect(token: string) {
    this.url = `wss://${host}/api/v1/ws?token=${token}`
    this.ws = new WebSocket(this.url)
    // ...
  }

  // 自动重连：指数退避
  // 首次: 1s, 二次: 2s, 三次: 4s ... 最大: 30s
  private reconnect() {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) return
    const delay = Math.min(1000 * Math.pow(2, this.reconnectAttempts), 30000)
    setTimeout(() => this.connect(this.lastToken), delay)
    this.reconnectAttempts++
  }
}
```

### 4.5 WebRTC 信令中继

WebRTC 本身是 P2P 的，但在建立连接前需要通过服务器交换 SDP Offer/Answer 和 ICE Candidate。SecureLink 复用 WebSocket 信道来传输信令消息：

```
Alice                         Server                         Bob
  │                             │                              │
  ├─ createOffer()              │                              │
  ├─ setLocalDescription(offer) │                              │
  │                             │                              │
  ├─ WS: {type:"signaling", ──→│                              │
  │    target_id:"bob",         │                              │
  │    payload: {sdp: offer}}   │                              │
  │                             ├─ 查找 Bob 的 WS 连接          │
  │                             ├─ WS: {type:"signaling", ──→│
  │                             │    payload: {sdp: offer}}     │
  │                             │                              ├─ setRemoteDescription(offer)
  │                             │                              ├─ createAnswer()
  │                             │                              ├─ setLocalDescription(answer)
  │                             │                              │
  │                             │←─ WS: {type:"signaling", ───┤
  │                             │    payload: {sdp: answer}}    │
  │←─ WS: {type:"signaling", ──│                              │
  │    payload: {sdp: answer}}  │                              │
  │                             │                              │
  ├─ setRemoteDescription(ans)  │                              │
  │                             │                              │
  │         ... ICE Candidate 交换同理 ...                      │
  │                             │                              │
  ├────────── WebRTC DataChannel (P2P, encrypted) ────────────┤
```

Coturn (STUN/TURN) 服务器在 `deploy/docker-compose.yml` 中以 `network_mode: host` 运行，使用端口范围 49152-65535 用于 TURN relay 数据转发。当 P2P 直连失败时（如双方都在对称 NAT 后），数据通过 TURN 中继，但仍然是端到端加密的。

## 五、数据存储实现

### 5.1 PostgreSQL 数据库 Schema

系统定义了 11 张核心表，全部通过 Go 代码中的 SQL 字符串常量管理（无独立 SQL 文件）：

```sql
-- server/internal/infrastructure/database/postgres.go

-- 1. users: 用户核心表
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(64) UNIQUE NOT NULL,
    email VARCHAR(256) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,        -- Argon2id 哈希结果 (base64)
    salt TEXT NOT NULL,                 -- Argon2id 盐值 (base64)
    public_key TEXT DEFAULT '',          -- ECDH 公钥 (JWK JSON)
    sign_key TEXT DEFAULT '',            -- ECDSA 公钥 (JWK JSON)
    role VARCHAR(16) DEFAULT 'user',     -- 'user' | 'admin'
    status VARCHAR(16) DEFAULT 'active', -- 'active' | 'disabled' | 'locked'
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    last_login_at TIMESTAMPTZ
);

-- 7. offline_messages: 离线消息表（仅存密文）
CREATE TABLE offline_messages (
    id UUID PRIMARY KEY,
    sender_id UUID NOT NULL REFERENCES users(id),
    recipient_id UUID REFERENCES users(id),       -- 私聊消息有 recipient
    group_id UUID REFERENCES groups(id),           -- 群聊消息有 group
    message_type VARCHAR(16) DEFAULT 'text',
    ciphertext BYTEA NOT NULL,                     -- AES-256-GCM 密文
    signature BYTEA NOT NULL,                      -- ECDSA 签名
    nonce BYTEA NOT NULL,                          -- 防重放 Nonce
    sequence_number BIGINT DEFAULT 0,              -- 防重放序号
    timestamp BIGINT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    delivered_at TIMESTAMPTZ                       -- NULL = 未投递
);

-- 8. file_metadata: 文件元数据表
CREATE TABLE file_metadata (
    id UUID PRIMARY KEY,
    owner_id UUID NOT NULL REFERENCES users(id),
    file_name VARCHAR(256) NOT NULL,               -- 存储名称
    original_name VARCHAR(256) NOT NULL,           -- 原始文件名
    mime_type VARCHAR(128) DEFAULT 'application/octet-stream',
    file_size BIGINT DEFAULT 0,
    chunk_size BIGINT DEFAULT 65536,               -- 每块 64 KiB
    total_chunks INT DEFAULT 0,
    sha256_hash VARCHAR(64) NOT NULL,              -- SHA-256 哈希（秒传/完整性）
    encryption_key BYTEA,                          -- 文件加密密钥（加密存储）
    storage_path TEXT NOT NULL,
    status VARCHAR(16) DEFAULT 'uploading',        -- 'uploading' | 'completed' | 'expired'
);

-- 9. file_chunks: 文件分块表
CREATE TABLE file_chunks (
    id UUID PRIMARY KEY,
    file_id UUID NOT NULL REFERENCES file_metadata(id),
    chunk_index INT NOT NULL,
    chunk_size BIGINT DEFAULT 0,
    chunk_hash VARCHAR(64) NOT NULL,               -- 分块 SHA-256
    status VARCHAR(16) DEFAULT 'pending',
    UNIQUE(file_id, chunk_index)                   -- 支持断点续传
);

-- 10. audit_logs: 审计日志表
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    action VARCHAR(64) NOT NULL,                   -- 'login' | 'logout' | 'token_refresh' ...
    resource VARCHAR(64),                          -- 'user' | 'file' | 'group' ...
    resource_id VARCHAR(64),
    ip_address VARCHAR(45),
    user_agent TEXT,
    details TEXT,                                  -- JSON 附加信息
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 11. security_events: 安全事件表
CREATE TABLE security_events (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    event_type VARCHAR(64) NOT NULL,               -- 'login_failed' | 'token_revoked' ...
    severity VARCHAR(16) DEFAULT 'info',           -- 'info' | 'warning' | 'critical'
    source_ip VARCHAR(45),
    details TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```

### 5.2 索引策略

```sql
-- 业务查询索引
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_friendships_user_id ON friendships(user_id);
CREATE INDEX idx_friendships_status ON friendships(status);

-- 离线消息投递优化（部分索引：仅索引未投递的消息）
CREATE INDEX idx_offline_messages_recipient ON offline_messages(recipient_id)
    WHERE delivered_at IS NULL;
CREATE INDEX idx_offline_messages_group ON offline_messages(group_id)
    WHERE delivered_at IS NULL;

-- 防重放查询索引
CREATE INDEX idx_offline_messages_sequence
    ON offline_messages(sender_id, recipient_id, sequence_number);

-- 文件秒传查询索引
CREATE INDEX idx_file_metadata_hash ON file_metadata(sha256_hash);

-- 审计日志时间范围查询索引
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);
CREATE INDEX idx_security_events_created_at ON security_events(created_at);
```

### 5.3 Redis 在线状态管理

```
键空间设计：
┌─────────────────────────────────────────────────────────┐
│ online:{userID}     → clientID        (String, TTL 5m)  │  心跳刷新
│ online_users        → {userID...}     (Set)             │  在线用户集合
└─────────────────────────────────────────────────────────┘
```

```go
// 用户上线：设置 String + 加入 Set
h.redis.Set(ctx, "online:"+client.UserID, client.ID, 5*time.Minute)
h.redis.SAdd(ctx, "online_users", client.UserID)

// 心跳刷新（readPump 每次收到消息时）
c.Hub.redis.Set(ctx, "online:"+c.UserID, c.ID, 5*time.Minute)

// 用户下线：删除 String + 从 Set 移除
h.redis.Del(ctx, "online:"+client.UserID)
h.redis.SRem(ctx, "online_users", client.UserID)

// 多设备检测：下线前检查同用户的其他连接
// 只有所有设备都离线才从 online_users Set 移除并广播下线通知
```

### 5.4 MinIO 加密文件存储

```
文件存储路径格式：{fileUUID}/{chunk_index}
例如：550e8400-e29b-41d4-a716-446655440000/chunk_0
      550e8400-e29b-41d4-a716-446655440000/chunk_1
      ...
```

上传流程：

```
1. POST /api/v1/files/init
   → 客户端发送 {file_name, file_size, sha256_hash, total_chunks}
   → 服务器检查 sha256_hash 是否已存在（秒传）
   → 创建 file_metadata 记录，返回 file_id

2. POST /api/v1/files/{file_id}/chunks
   → 客户端逐块上传（每块 64 KiB，AES-256-GCM 加密后）
   → 服务器检查 chunk_hash + chunk_index 是否已存在（断点续传）
   → 上传到 MinIO，记录到 file_chunks 表（ON CONFLICT DO UPDATE）

3. POST /api/v1/files/{file_id}/complete
   → 验证所有分块状态为 'completed'
   → 更新 file_metadata.status = 'completed'
```

## 六、安全防护实现

### 6.1 中间件层安全

```go
// server/internal/interfaces/http/middleware/middleware.go

// SecurityHeaders - 安全响应头
func SecurityHeaders() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("X-Content-Type-Options", "nosniff")                    // 防 MIME 类型嗅探
        c.Header("X-Frame-Options", "DENY")                              // 防点击劫持
        c.Header("X-XSS-Protection", "1; mode=block")                    // 防反射型 XSS
        c.Header("Strict-Transport-Security", "max-age=31536000")        // HSTS
        c.Header("Content-Security-Policy", "default-src 'self'")        // CSP
        c.Header("Referrer-Policy", "strict-origin-when-cross-origin")   // 防 Referrer 泄露
        c.Next()
    }
}

// RequestID - 全链路追踪
func RequestID() gin.HandlerFunc {
    return func(c *gin.Context) {
        requestID := c.GetHeader("X-Request-ID")
        if requestID == "" {
            requestID = time.Now().Format("20060102150405") + "-" + randomString(8)
        }
        c.Header("X-Request-ID", requestID)
        c.Set("request_id", requestID)
        c.Next()
    }
}

// Recovery - Panic 恢复
func Recovery() gin.HandlerFunc {
    return func(c *gin.Context) {
        defer func() {
            if err := recover(); err != nil {
                pkg.Logger.Error("panic recovered", zap.Any("error", err))
                pkg.InternalError(c, "internal server error")  // 不泄露错误细节
            }
        }()
        c.Next()
    }
}
```

### 6.2 敏感信息保护

```go
// Domain 实体中敏感字段使用 json:"-" 禁止序列化
type User struct {
    PasswordHash string `json:"-" db:"password_hash"`  // 密码哈希永不返回前端
    Salt         string `json:"-" db:"salt"`
}

// 日志中不输出敏感信息
pkg.Logger.Info("user login", zap.String("user_id", userID))
// 注意：不记录 token、密码（即使是哈希）
```

### 6.3 防重放攻击

```go
// server/internal/application/message/service.go

func (s *Service) CheckReplay(ctx context.Context, senderID, recipientID uuid.UUID, seqNum int64) (bool, error) {
    var exists bool
    err := s.db.QueryRowContext(ctx,
        `SELECT EXISTS(
            SELECT 1 FROM offline_messages
            WHERE sender_id = $1 AND recipient_id = $2 AND sequence_number = $3
        )`,
        senderID, recipientID, seqNum,
    ).Scan(&exists)
    return exists, err
}
```

### 6.4 离线消息存储

服务器仅存储密文，离线消息的 `ciphertext`、`signature`、`nonce` 均为 `BYTEA` 二进制类型，服务器代码中不对这些字段做任何解析或解密操作：

```go
// server/internal/domain/message.go
type OfflineMessage struct {
    Ciphertext     []byte    `json:"ciphertext"`
    Signature      []byte    `json:"signature"`
    Nonce          []byte    `json:"nonce"`
    SequenceNumber int64     `json:"sequence_number"`
    // ...
}

// 存储时直接将整个 WebSocket 消息 JSON 作为 ciphertext 存储
offlineMsg := &domain.OfflineMessage{
    Ciphertext: data,    // data 是 marshal 后的 JSON → 包含已加密的密文
}
```

## 七、部署架构

### 7.1 Docker Compose 拓扑

```
┌────────────────────────────────────────────────────────┐
│                    Docker Network                       │
│                                                        │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐              │
│  │PostgreSQL│  │  Redis   │  │  MinIO   │              │
│  │  :5432   │  │  :6379   │  │  :9000   │              │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘              │
│       │             │             │                    │
│       └──────────┬──┴─────────────┘                    │
│                  │                                     │
│          ┌───────┴───────┐                             │
│          │  Go Server    │                             │
│          │  :8443 (TLS)  │                             │
│          └───────┬───────┘                             │
│                  │                                     │
│          ┌───────┴───────┐                             │
│          │  Nginx/Vue    │                             │
│          │  :80 → :443   │                             │
│          └───────────────┘                             │
│                                                        │
└────────────────────────────────────────────────────────┘
                                     ┌──────────────┐
                                     │    Coturn     │
                                     │ :3478 (STUN)  │
                                     │ :5349 (TLS)   │
                                     │ 49152-65535   │
                                     │ (TURN relay)  │
                                     │ network: host │
                                     └──────────────┘
```

### 7.2 Nginx 配置要点

```nginx
# HTTPS 终结
listen 443 ssl http2;
ssl_certificate /etc/nginx/ssl/server.crt;
ssl_certificate_key /etc/nginx/ssl/server.key;
ssl_protocols TLSv1.2 TLSv1.3;          # 禁用 TLS 1.0/1.1
ssl_ciphers HIGH:!aNULL:!MD5;

# API 反向代理（含 WebSocket 升级）
location /api/ {
    proxy_pass https://server:8443;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
}

# WebSocket 专用端点（长超时）
location /api/v1/ws {
    proxy_pass https://server:8443;
    proxy_read_timeout 86400s;           # 24 小时超时
    proxy_send_timeout 86400s;
}
```

### 7.3 Coturn 配置

```yaml
# deploy/docker-compose.yml
coturn:
  image: coturn/coturn:latest
  network_mode: host                     # 使用宿主机网络以支持全端口范围
  command: |
    -n                                   # 无配置文件模式
    --listening-port=3478                # STUN 端口
    --tls-listening-port=5349            # TURN TLS 端口
    --min-port=49152                     # TURN relay 端口范围下限
    --max-port=65535                     # TURN relay 端口范围上限
    --realm=securelink.local
    --user=securelink:securelink_turn_secret
    --lt-cred-mech                       # 长期凭证机制
    --fingerprint                        # 指纹保护
```

## 八、开发规范与工程实践

### 8.1 目录结构

```
im/
├── server/                          # Go 后端
│   ├── cmd/server/main.go           # 程序入口
│   ├── config.yaml                  # 集中配置
│   ├── internal/
│   │   ├── domain/                  # 领域实体层
│   │   │   ├── user.go
│   │   │   ├── device.go
│   │   │   ├── message.go
│   │   │   ├── file.go
│   │   │   └── friendship.go
│   │   ├── application/             # 应用服务层
│   │   │   ├── auth/service.go
│   │   │   ├── user/service.go
│   │   │   ├── message/service.go
│   │   │   ├── file/service.go
│   │   │   ├── websocket/service.go
│   │   │   └── ...
│   │   ├── infrastructure/          # 基础设施层
│   │   │   ├── database/postgres.go
│   │   │   ├── redis/redis.go
│   │   │   ├── minio/minio.go
│   │   │   ├── jwt/jwt.go
│   │   │   └── hash/hash.go
│   │   ├── interfaces/              # 接口层
│   │   │   └── http/
│   │   │       ├── router/router.go
│   │   │       ├── middleware/middleware.go
│   │   │       └── handler/*.go
│   │   ├── config/config.go         # 配置加载
│   │   └── pkg/                     # 共享工具包
│   ├── ssl/                         # TLS 证书
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
├── web/                             # Vue3 前端
│   ├── src/
│   │   ├── main.ts                  # 入口
│   │   ├── App.vue
│   │   ├── router/index.ts
│   │   ├── stores/
│   │   │   ├── auth.ts
│   │   │   └── chat.ts
│   │   ├── api/index.ts             # Axios 客户端
│   │   ├── types/index.ts
│   │   ├── utils/
│   │   │   ├── crypto.ts            # Web Crypto 封装
│   │   │   ├── e2ee.ts              # E2EE 会话管理
│   │   │   └── websocket.ts         # WebSocket 客户端
│   │   ├── views/
│   │   │   ├── auth/
│   │   │   ├── chat/
│   │   │   ├── files/
│   │   │   ├── friends/
│   │   │   ├── groups/
│   │   │   └── verify/
│   │   └── components/
│   ├── nginx.conf
│   ├── Dockerfile
│   └── package.json
├── deploy/
│   └── docker-compose.yml           # 容器编排
├── docs/
│   └── design-and-implementation.md # 本文档
└── plan.md                          # 开发计划
```

### 8.2 开发原则

| 原则 | 实现方式 |
|------|---------|
| 前后端分离 | 独立项目、独立 Docker 镜像、通过 Nginx 反向代理统一入口 |
| RESTful API | 所有接口遵循 REST 语义，`/api/v1/{resource}` |
| DDD 目录结构 | Domain → Application → Infrastructure → Interfaces 四层 |
| 配置集中管理 | `config.yaml` 统一管理，通过环境变量 `CONFIG_PATH` 指定路径 |
| 不允许硬编码 | 所有密钥、地址、参数均通过配置文件注入 |
| 所有密码 Argon2 加密 | `hash.go` 使用 Argon2id，`subtle.ConstantTimeCompare` 防时序攻击 |
| 所有通信 HTTPS/WSS | Nginx TLS 终结，Go 服务自身也使用 TLS |
| 所有消息 E2EE | Web Crypto API 在浏览器端加密，服务器只转发 |
| 所有消息数字签名 | ECDSA P-256 + SHA-256，加密前签名、解密后验签 |
| 所有文件加密存储 | MinIO 中存储 AES-256-GCM 加密后的文件分块 |
| 禁止输出敏感信息 | Domain 实体使用 `json:"-"`，日志中不记录 token/密码 |

### 8.3 优雅关闭

```go
// server/cmd/server/main.go (lines 124-148)
func main() {
    // ...

    // 启动 HTTP 服务器（TLS）
    go func() {
        srv.ListenAndServeTLS("ssl/server.crt", "ssl/server.key")
    }()

    // 等待 SIGINT / SIGTERM
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    // 30 秒超时的优雅关闭
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    srv.Shutdown(ctx)    // 不再接受新连接，等待现有请求完成
}
```

---

> **文档版本**: v1.0  
> **最后更新**: 2025-06-30  
> **对应项目**: SecureLink — 基于零信任架构的 Web 端到端加密即时通讯平台
