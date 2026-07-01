# SecureLink Development Plan

> 基于零信任架构的 Web 端到端加密即时通讯平台开发计划

---

# 1. 项目目标

开发一套基于 Web 的安全即时通讯平台，用户通过浏览器访问系统完成即时通信，无需安装客户端。

系统采用 Browser/Server（B/S）架构，以 HTTPS + WebSocket + WebRTC 为通信基础，实现浏览器之间的端到端安全通信。

系统设计目标：

- Web平台部署
- 即时通讯
- WebRTC P2P通信
- 端到端加密(E2EE)
- 数字签名
- 前向保密(PFS)
- 零信任认证
- 离线消息密文存储
- 文件加密传输
- 安全审计
- Docker部署

---

# 2. 技术架构

## 前端

- Vue3
- TypeScript
- Vite
- Pinia
- Vue Router
- Element Plus
- WebRTC
- WebSocket
- Web Crypto API

## 后端

- Go
- Gin
- PostgreSQL
- Redis
- MinIO
- JWT
- WebSocket
- STUN/TURN(coturn)

---

# 3. 系统模块

## 服务端

- API Gateway
- Authentication Service
- User Service
- Friend Service
- WebSocket Gateway
- Signaling Service
- Message Relay
- File Service
- Audit Service
- Notification Service

## Web端

- 登录模块
- 用户中心
- 好友管理
- 会话模块
- 群聊模块
- WebRTC模块
- Web Crypto模块
- 文件管理
- 设置中心
- 审计日志查看

---

# 4. 安全架构

系统必须采用 Zero Trust 安全模型。

## 身份认证

- JWT
- Refresh Token
- RBAC权限控制
- 设备绑定
- Token自动刷新

## 通信安全

所有HTTP接口使用HTTPS。

所有实时通信使用WSS。

聊天数据通过WebRTC DataChannel传输。

服务器不得保存聊天明文。

## 端到端加密

浏览器生成密钥。

使用ECDH生成共享密钥。

通过HKDF派生AES Session Key。

所有消息采用AES-256-GCM加密。

服务器仅转发密文。

## 数字签名

浏览器生成Ed25519密钥。

发送消息时：

Message

↓

AES加密

↓

Ed25519签名

↓

发送

接收端：

验签

↓

解密

↓

显示

## 前向保密

每个聊天会话生成新的Session Key。

重新建立连接必须重新协商密钥。

历史密钥不得重复使用。

## 防重放攻击

所有消息包含：

- UUID
- Timestamp
- Nonce
- Sequence Number

服务器与客户端均进行重放检测。

---

# 5. 离线消息

服务器仅缓存密文。

数据库不得保存：

- 明文
- AES Key
- 私钥

用户上线后：

获取密文

↓

浏览器解密

↓

显示聊天记录

---

# 6. 文件传输

流程：

文件

↓

分块

↓

AES加密

↓

SHA256

↓

数字签名

↓

WebRTC传输

↓

完整性校验

↓

解密

↓

保存

支持：

- 大文件
- 秒传(Hash)
- 断点续传
- 下载恢复

---

# 7. 安全审计

记录：

- 登录
- 登出
- Token刷新
- 建立连接
- 文件上传
- 文件下载
- 权限变更
- 管理员操作
- 系统异常

聊天内容不得进入日志。

---

# 8. 数据库

核心表：

- users
- devices
- friendships
- groups
- group_members
- sessions
- offline_messages
- file_metadata
- audit_logs
- security_events

---

# 9. 开发顺序

Phase 1

- 用户系统
- 登录
- JWT
- 数据库

Phase 2

- WebSocket
- 在线状态
- 好友系统

Phase 3

- WebRTC
- Signaling
- DataChannel

Phase 4

- Web Crypto
- E2EE
- 数字签名

Phase 5

- 文件传输

Phase 6

- 离线消息

Phase 7

- 群聊

Phase 8

- 安全审计

Phase 9

- Docker部署

Phase 10

- 系统测试

---

# 10. 开发规范

所有代码遵循以下原则：

- 前后端分离
- RESTful API
- DDD目录结构
- 配置集中管理
- 不允许硬编码
- 所有接口Swagger/OpenAPI
- 单元测试覆盖核心模块
- 所有异常统一处理
- 所有日志统一格式
- 禁止输出敏感信息
- 所有密码Argon2加密
- 所有通信HTTPS/WSS
- 所有消息E2EE
- 所有消息必须数字签名
- 所有文件必须加密存储
- 所有功能均需通过安全测试后方可合并

最终目标：

构建一套可工程化部署、支持零信任认证、端到端加密、数字签名、前向保密、离线消息密文存储及安全审计能力的现代Web安全即时通讯平台。
