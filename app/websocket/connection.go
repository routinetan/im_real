package websocket

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/google/uuid"
)

type Connection struct {
	ID         uuid.UUID
	UserID     string
	Conn       *ghttp.WebSocket
	WriteChan  chan []byte
	ReadChan   chan []byte
	Context    context.Context
	Cancel     context.CancelFunc
	mu         sync.RWMutex
	IsAlive    bool
	LastActive time.Time
}

type ConnectionManager struct {
	connections map[string]*Connection
	mu          sync.RWMutex
	logger      *glog.Logger
}

func NewConnectionManager(logger *glog.Logger) *ConnectionManager {
	return &ConnectionManager{
		connections: make(map[string]*Connection),
		logger:      logger,
	}
}

func (cm *ConnectionManager) Register(conn *Connection) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.connections[conn.UserID] = conn
	cm.logger.Info(context.TODO(), "用户 %s WebSocket连接已建立", conn.UserID)
}

func (cm *ConnectionManager) Unregister(conn *Connection) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	delete(cm.connections, conn.UserID)
	cm.logger.Info(context.TODO(), "用户 %s WebSocket连接已断开", conn.UserID)
}

func (cm *ConnectionManager) GetUserConnections(userID string) []*Connection {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var connections []*Connection
	if conn, exists := cm.connections[userID]; exists {
		connections = append(connections, conn)
	}
	return connections
}

func (cm *ConnectionManager) GetAllConnections() []*Connection {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var connections []*Connection
	for _, conn := range cm.connections {
		connections = append(connections, conn)
	}
	return connections
}

func NewConnection(ws *ghttp.WebSocket, userID string, connectionID string, logger *glog.Logger) *Connection {
	ctx, cancel := context.WithCancel(context.Background())

	return &Connection{
		ID:         uuid.MustParse(connectionID),
		UserID:     userID,
		Conn:       ws,
		WriteChan:  make(chan []byte, 100),
		ReadChan:   make(chan []byte, 100),
		Context:    ctx,
		Cancel:     cancel,
		IsAlive:    true,
		LastActive: time.Now(),
	}
}

// SendMessage 发送消息到连接
func (c *Connection) SendMessage(data []byte) error {
	select {
	case c.WriteChan <- data:
		return nil
	default:
		return nil
	}
}

// Close 关闭连接
func (c *Connection) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.IsAlive {
		return
	}

	c.IsAlive = false
	c.Cancel()
	close(c.WriteChan)
	close(c.ReadChan)
}

// SendJSON 发送JSON消息
func (c *Connection) SendJSON(msg interface{}) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return c.SendMessage(data)
}

// ReadMessage 读取消息
func (c *Connection) ReadMessage() ([]byte, error) {
	select {
	case data := <-c.ReadChan:
		return data, nil
	case <-c.Context.Done():
		return nil, c.Context.Err()
	}
}

type Error string

const (
	ErrChannelFull Error = "写入通道已满"
)

func (e Error) Error() string {
	return string(e)
}
