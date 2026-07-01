package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/securelink/server/internal/application/message"
	"github.com/securelink/server/internal/domain"
	"github.com/securelink/server/internal/infrastructure/jwt"
	"github.com/securelink/server/internal/infrastructure/redis"
	"github.com/securelink/server/internal/pkg"
	"go.uber.org/zap"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// WSMessage WebSocket消息结构
type WSMessage struct {
	Type           string          `json:"type"`
	SenderID       string          `json:"sender_id,omitempty"`
	SenderClientID string          `json:"-"`
	TargetID       string          `json:"target_id,omitempty"`
	GroupID        string          `json:"group_id,omitempty"`
	Payload        json.RawMessage `json:"payload,omitempty"`
	Timestamp      int64           `json:"timestamp"`
	Nonce          string          `json:"nonce,omitempty"`
}

// Client WebSocket客户端
type Client struct {
	ID       string
	UserID   string
	Conn     *websocket.Conn
	Send     chan []byte
	Hub      *Hub
	mu       sync.Mutex
	closed   bool
}

// Hub WebSocket连接中心
type Hub struct {
	clients    map[string]*Client
	register   chan *Client
	unregister chan *Client
	broadcast  chan *WSMessage
	mu         sync.RWMutex
	jwtMgr     *jwt.Manager
	redis      *redis.Client
	msgService *message.Service
}

// NewHub 创建Hub
func NewHub(jwtMgr *jwt.Manager, redisClient *redis.Client, msgService *message.Service) *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		register:   make(chan *Client, 256),
		unregister: make(chan *Client, 256),
		broadcast:  make(chan *WSMessage, 1024),
		jwtMgr:     jwtMgr,
		redis:      redisClient,
		msgService: msgService,
	}
}

// Run 运行Hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.ID] = client
			h.mu.Unlock()

			// 更新在线状态
			ctx := context.Background()
			h.redis.Set(ctx, "online:"+client.UserID, client.ID, 5*time.Minute)
			h.redis.SAdd(ctx, "online_users", client.UserID)

			pkg.Logger.Info("client connected",
				zap.String("client_id", client.ID),
				zap.String("user_id", client.UserID),
			)

			// 通知所有客户端该用户上线
			h.broadcastPresence(client.UserID, true)
			// 向新连接的客户端发送当前所有在线用户列表
			h.sendOnlineUsers(client)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.ID]; ok {
				delete(h.clients, client.ID)
				close(client.Send)
			}
			h.mu.Unlock()

			ctx := context.Background()
			h.redis.Del(ctx, "online:"+client.UserID)
			h.redis.SRem(ctx, "online_users", client.UserID)

			pkg.Logger.Info("client disconnected",
				zap.String("client_id", client.ID),
				zap.String("user_id", client.UserID),
			)

			// 检查该用户是否还有其他设备在线
			stillOnline := false
			h.mu.RLock()
			for _, c := range h.clients {
				if c.UserID == client.UserID {
					stillOnline = true
					break
				}
			}
			h.mu.RUnlock()
			// 只有所有设备都离线才通知离线
			if !stillOnline {
				h.broadcastPresence(client.UserID, false)
			}

		case msg := <-h.broadcast:
			h.handleBroadcast(msg)
		}
	}
}

// broadcastPresence 广播用户在线状态变化
func (h *Hub) broadcastPresence(userID string, online bool) {
	presence := map[string]interface{}{
		"type":    "presence",
		"user_id": userID,
		"online":  online,
	}
	data, err := json.Marshal(presence)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, client := range h.clients {
		if client.UserID != userID {
			select {
			case client.Send <- data:
			default:
			}
		}
	}
}

// sendOnlineUsers 向指定客户端发送当前所有在线用户列表
func (h *Hub) sendOnlineUsers(client *Client) {
	h.mu.RLock()
	onlineIDs := make([]string, 0)
	seen := make(map[string]bool)
	for _, c := range h.clients {
		if !seen[c.UserID] {
			onlineIDs = append(onlineIDs, c.UserID)
			seen[c.UserID] = true
		}
	}
	h.mu.RUnlock()

	msg := map[string]interface{}{
		"type":  "online_users",
		"users": onlineIDs,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	select {
	case client.Send <- data:
	default:
	}
}

// handleBroadcast 处理广播消息
func (h *Hub) handleBroadcast(msg *WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		pkg.Logger.Error("failed to marshal message", zap.Error(err))
		return
	}

	switch msg.Type {
	case "chat_message", "file_message":
		// 私聊消息：转发给目标用户和发送者的其他设备
		delivered := false
		h.mu.RLock()
		for _, client := range h.clients {
			if client.UserID == msg.TargetID {
				select {
				case client.Send <- data:
					delivered = true
				default:
					go h.tryStoreOffline(msg, data)
					delivered = true // 标记为已处理（存储离线）
				}
			}
			// 同时转发给发送者的其他设备（多设备同步），排除发送客户端自身
			if client.UserID == msg.SenderID && client.ID != msg.SenderClientID {
				select {
				case client.Send <- data:
				default:
				}
			}
		}
		h.mu.RUnlock()
		// 如果目标用户不在线，存储离线消息
		if !delivered {
			go h.tryStoreOffline(msg, data)
		}

	case "group_message":
		// 群聊消息：转发给群内所有在线成员（排除发送客户端自身，但包括发送者的其他设备）
		h.mu.RLock()
		for _, client := range h.clients {
			if client.ID != msg.SenderClientID {
				select {
				case client.Send <- data:
				default:
				}
			}
		}
		h.mu.RUnlock()

	case "signaling":
		// WebRTC信令消息
		h.mu.RLock()
		for _, client := range h.clients {
			if client.UserID == msg.TargetID {
				select {
				case client.Send <- data:
				default:
				}
				break
			}
		}
		h.mu.RUnlock()

	case "typing", "read_receipt":
		// 状态消息
		h.mu.RLock()
		for _, client := range h.clients {
			if client.UserID == msg.TargetID {
				select {
				case client.Send <- data:
				default:
				}
				break
			}
		}
		h.mu.RUnlock()
	}
}

// tryStoreOffline 尝试存储离线消息
func (h *Hub) tryStoreOffline(msg *WSMessage, data []byte) {
	ctx := context.Background()
	senderID, _ := uuid.Parse(msg.SenderID)
	recipientID, _ := uuid.Parse(msg.TargetID)

	// 存储 payload 原始 JSON（包含 ciphertext / iv / nonce / signature），
	// 而不是整个 WSMessage JSON，这样前端取回后可直接解析出各字段用于解密。
	offlineMsg := &domain.OfflineMessage{
		SenderID:    senderID,
		RecipientID: recipientID,
		MessageType: domain.MessageType(msg.Type),
		Ciphertext:  msg.Payload,
		Timestamp:   msg.Timestamp,
	}

	if err := h.msgService.StoreOfflineMessage(ctx, offlineMsg); err != nil {
		pkg.Logger.Error("failed to store offline message", zap.Error(err))
	}
}

// IsUserOnline 检查用户是否在线
func (h *Hub) IsUserOnline(userID string) bool {
	ctx := context.Background()
	exists, _ := h.redis.Exists(ctx, "online:"+userID)
	return exists > 0
}

// GetOnlineUsers 获取在线用户列表
func (h *Hub) GetOnlineUsers() []string {
	ctx := context.Background()
	users, _ := h.redis.SMembers(ctx, "online_users")
	return users
}

// HandleWebSocket 处理WebSocket连接
func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "missing token", http.StatusUnauthorized)
		return
	}

	claims, err := h.jwtMgr.ValidateToken(token)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		pkg.Logger.Error("failed to upgrade websocket", zap.Error(err))
		return
	}

	client := &Client{
		ID:     fmt.Sprintf("%s_%s", claims.UserID, uuid.New().String()[:8]),
		UserID: claims.UserID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
		Hub:    h,
	}

	h.register <- client

	go client.writePump()
	go client.readPump()
}

// writePump 写消息泵
func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// readPump 读消息泵
func (c *Client) readPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(65536)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				pkg.Logger.Error("websocket error", zap.Error(err))
			}
			break
		}

		var msg WSMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			pkg.Logger.Error("failed to unmarshal ws message", zap.Error(err))
			continue
		}

		msg.SenderID = c.UserID
		msg.SenderClientID = c.ID
		c.Hub.broadcast <- &msg

		// 更新在线状态
		ctx := context.Background()
		c.Hub.redis.Set(ctx, "online:"+c.UserID, c.ID, 5*time.Minute)
	}
}
