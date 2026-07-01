# SecureLink — 零信任端到端加密即时通讯平台

基于 Web 的安全即时通讯平台，采用 B/S 架构，以 HTTPS + WebSocket + WebRTC 为通信基础，实现浏览器之间的端到端安全通信。

## 安全特性

- **端到端加密 (E2EE)** — ECDH (P-256) 密钥协商 + AES-256-GCM 消息加密，服务器永不接触明文
- **数字签名** — ECDSA (P-256) + SHA-256，每条消息可验证发送者身份
- **前向保密 (PFS)** — 每次会话独立派生密钥，历史密钥不可回溯
- **零信任认证** — JWT + Refresh Token + RBAC 权限控制 + 设备绑定
- **离线消息密文存储** — 服务器仅存储 AES-256-GCM 密文，不解密
- **文件加密传输** — 分块 AES 加密 + SHA-256 完整性校验
- **安全审计** — 登录/连接/文件操作/权限变更全记录，聊天内容不入日志
- **防重放攻击** — Nonce + Sequence Number 双重防护

## 技术架构

| 层级 | 技术 |
|------|------|
| 前端 | Vue 3 + TypeScript + Vite + Pinia + Element Plus |
| 后端 | Go + Gin + PostgreSQL + Redis + MinIO |
| 加密 | Web Crypto API (ECDH + AES-256-GCM + ECDSA) |
| 通信 | WebSocket + WebRTC + HTTPS/WSS |
| 部署 | Docker Compose + Nginx + Coturn (STUN/TURN) |

## 项目结构

```
im/
├── server/                 # Go 后端 (Gin + DDD)
│   ├── cmd/server/         # 入口
│   ├── internal/
│   │   ├── domain/         # 领域实体
│   │   ├── application/    # 服务层
│   │   ├── infrastructure/ # 基础设施 (DB/JWT/Hash/Redis)
│   │   ├── interfaces/     # HTTP handlers + router
│   │   └── config/         # 配置
│   └── config.yaml
├── web/                    # Vue 3 前端
│   └── src/
│       ├── utils/          # crypto.ts, e2ee.ts, websocket.ts
│       ├── stores/         # Pinia stores (auth, chat)
│       ├── views/          # 视图组件
│       └── types/          # TypeScript 类型
├── deploy/                 # Docker Compose + Nginx + Coturn
├── docs/                   # 文档
└── plan.md                 # 开发计划
```

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 18+
- Docker & Docker Compose
- PostgreSQL 16+
- Redis 7+

### 本地开发

**后端：**

```bash
cd server
cp config.example.yaml config.yaml  # 编辑数据库等配置
go run cmd/server/main.go
```

**前端：**

```bash
cd web
npm install
npm run dev
```

### Docker 部署

```bash
cd deploy
docker-compose up -d
```

## 加密流程

```
发送：                                接收：
明文                                  密文
  ↓                                     ↓
AES-256-GCM 加密                      ECDSA 验签
  ↓                                     ↓
ECDSA 签名                            AES-256-GCM 解密
  ↓                                     ↓
WebSocket 发送                        明文显示
```

密钥协商：浏览器端生成 ECDH P-256 密钥对 → 交换公钥 → ECDH 派生共享密钥 → AES-256-GCM 会话密钥。

## 许可证

[MIT](LICENSE)
