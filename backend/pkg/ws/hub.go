package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Message WebSocket 推送消息
type Message struct {
	Type string `json:"type"` // "new_booking"
	Data any    `json:"data"`
}

// Hub 管理所有 WebSocket 连接，按租户分组
type Hub struct {
	mu      sync.RWMutex
	tenants map[uint]map[*websocket.Conn]bool // tenantID → connections
}

var DefaultHub = &Hub{tenants: make(map[uint]map[*websocket.Conn]bool)}

// Register 注册一个新连接
func (h *Hub) Register(tenantID uint, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.tenants[tenantID] == nil {
		h.tenants[tenantID] = make(map[*websocket.Conn]bool)
	}
	h.tenants[tenantID][conn] = true
	log.Printf("[WS] 租户 %d 新连接 (当前 %d 个)", tenantID, len(h.tenants[tenantID]))
}

// Unregister 移除连接
func (h *Hub) Unregister(tenantID uint, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if conns, ok := h.tenants[tenantID]; ok {
		delete(conns, conn)
		if len(conns) == 0 {
			delete(h.tenants, tenantID)
		}
	}
	conn.Close()
}

// BroadcastToTenant 向指定租户的所有管理端连接推送消息
func (h *Hub) BroadcastToTenant(tenantID uint, msg Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	conns, ok := h.tenants[tenantID]
	if !ok {
		return
	}

	data, _ := json.Marshal(msg)
	for conn := range conns {
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("[WS] 推送失败: %v", err)
			conn.Close()
			delete(conns, conn)
		}
	}
}

// HandleWS 处理 WebSocket 升级请求
func (h *Hub) HandleWS(w http.ResponseWriter, r *http.Request, tenantID uint) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[WS] 升级失败: %v", err)
		return
	}

	h.Register(tenantID, conn)
	defer h.Unregister(tenantID, conn)

	// 保持连接，读循环（ping/pong 由 gorilla 自动处理）
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}
