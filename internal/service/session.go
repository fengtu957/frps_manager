package service

import (
	"sync"
	"time"
)

// Session 会话信息
type Session struct {
	Token     string    // 会话token
	Username  string    // 用户名
	ExpiresAt time.Time // 过期时间
}

// SessionManager 会话管理器（内存缓存）
type SessionManager struct {
	sessions sync.Map // map[string]*Session
	mu       sync.RWMutex
}

// NewSessionManager 创建会话管理器
func NewSessionManager() *SessionManager {
	sm := &SessionManager{}
	// 启动清理过期会话的goroutine
	go sm.cleanupExpiredSessions()
	return sm
}

// CreateSession 创建会话
func (sm *SessionManager) CreateSession(token, username string, timeout time.Duration) {
	session := &Session{
		Token:     token,
		Username:  username,
		ExpiresAt: time.Now().Add(timeout),
	}
	sm.sessions.Store(token, session)
}

// GetSession 获取会话
func (sm *SessionManager) GetSession(token string) (*Session, bool) {
	value, ok := sm.sessions.Load(token)
	if !ok {
		return nil, false
	}
	session := value.(*Session)
	// 检查是否过期
	if time.Now().After(session.ExpiresAt) {
		sm.sessions.Delete(token)
		return nil, false
	}
	return session, true
}

// DeleteSession 删除会话
func (sm *SessionManager) DeleteSession(token string) {
	sm.sessions.Delete(token)
}

// cleanupExpiredSessions 定期清理过期会话
func (sm *SessionManager) cleanupExpiredSessions() {
	ticker := time.NewTicker(5 * time.Minute) // 每5分钟清理一次
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now()
		sm.sessions.Range(func(key, value interface{}) bool {
			session := value.(*Session)
			if now.After(session.ExpiresAt) {
				sm.sessions.Delete(key)
			}
			return true
		})
	}
}
