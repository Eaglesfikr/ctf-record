package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

// 用户凭据结构体，包含用户名、密码和是否为管理员的字段
type UserCreds struct {
	Username string `json:"username"`
	Password string `json:"password"`
	IsAdmin  bool   `json:"is_admin"`
}

// 会话存储结构体，包含会话ID到用户凭据的映射
type SessionStore struct {
	sync.Mutex
	sessions map[string]UserCreds // sessionID -> UserCreds
}

// 初始化一个新的会话存储实例
func NewSessionStore() *SessionStore {
	return &SessionStore{sessions: make(map[string]UserCreds)}
}

// 用户数据库结构体，包含用户名到用户凭据的映射
type UserDB struct {
	sync.Mutex
	users map[string]UserCreds // username -> creds
}

// 初始化一个新的用户数据库实例
func NewUserDB() *UserDB {
	return &UserDB{users: make(map[string]UserCreds)}
}

// 认证结构体，包含管理员密码、会话存储和用户数据库
type Auth struct {
	AdminPassword string
	Store         *SessionStore
	UserDB        *UserDB
}

// 处理用户注册请求的处理器函数
func (a *Auth) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var c UserCreds
	// 解码请求体中的 JSON 数据到 UserCreds 结构体 c 中
	json.NewDecoder(r.Body).Decode(&c)

	// 如果用户名或密码为空，返回错误
	if c.Username == "" || c.Password == "" {
		http.Error(w, "username and password required", http.StatusBadRequest)
		return
	}

	// 如果尝试注册为管理员，返回错误
	if c.Username == "admin" {
		http.Error(w, "cannot register as admin", http.StatusForbidden)
		return
	}

	// 锁定用户数据库以确保线程安全
	a.UserDB.Lock()
	defer a.UserDB.Unlock()

	// 检查用户名是否已经存在，如果存在，返回错误
	if _, exists := a.UserDB.users[c.Username]; exists {
		http.Error(w, "username already exists", http.StatusConflict)
		return
	}

	// 将新用户添加到用户数据库中
	a.UserDB.users[c.Username] = c

	// 返回注册成功的消息
	w.Write([]byte("register success"))
}

// 处理用户登录请求的处理器函数
func (a *Auth) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var c UserCreds
	// 解码请求体中的 JSON 数据到 UserCreds 结构体 c 中
	json.NewDecoder(r.Body).Decode(&c)

	// 锁定用户数据库以确保线程安全
	a.UserDB.Lock()
	defer a.UserDB.Unlock()

	// 获取用户凭据
	user, ok := a.UserDB.users[c.Username]

	// 检查用户是否存在且密码正确
	if ok && user.Password == c.Password {
		// 如果用户名是 "admin" 且密码匹配管理员密码，设置 IsAdmin 为 true
		if user.Username == "admin" && user.Password == a.AdminPassword {
			user.IsAdmin = true
		}

		// 生成一个新的会话ID
		sessionID := GenRandomSeq(32)

		// 锁定会话存储以确保线程安全
		a.Store.Lock()
		defer a.Store.Unlock()

		// 将用户凭据存储到会话存储中
		a.Store.sessions[sessionID] = user

		// 设置 HTTP Cookie
		http.SetCookie(w, &http.Cookie{Name: "session_id", Value: sessionID, Path: "/"})

		// 返回登录成功的消息
		fmt.Fprintf(w, "user %s logged in", user.Username)
		return
	}

	// 如果用户名或密码不正确，返回错误
	http.Error(w, "invalid credentials", http.StatusUnauthorized)
}

// 处理用户登出请求的处理器函数
func (a *Auth) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// 获取 HTTP Cookie
	cookie, err := r.Cookie("session_id")
	if err != nil {
		// 如果没有找到会话ID，返回错误
		http.Error(w, "no session, are you logged in?", http.StatusInternalServerError)
		return
	}

	// 锁定会话存储以确保线程安全
	a.Store.Lock()
	defer a.Store.Unlock()

	// 删除会话存储中的会话ID
	delete(a.Store.sessions, cookie.Value)

	// 返回登出成功的消息
	w.Write([]byte("user logged out"))
}

// 装饰器函数，确保只有管理员用户才能访问特定的处理器函数
func (a *Auth) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 获取 HTTP Cookie
		cookie, err := r.Cookie("session_id")
		if err != nil {
			// 如果没有找到会话ID，返回未登录错误
			http.Error(w, "not logged in", http.StatusUnauthorized)
			return
		}

		// 锁定会话存储以确保线程安全
		a.Store.Lock()
		defer a.Store.Unlock()

		// 获取用户凭据
		user, ok := a.Store.sessions[cookie.Value]

		// 检查用户是否存在且是管理员
		if !ok || !user.IsAdmin {
			// 如果不是管理员，返回权限不足错误
			http.Error(w, "admin only", http.StatusForbidden)
			return
		}

		// 如果是管理员，调用下一个处理器函数
		next(w, r)
	}
}


