package main

import (
	"log"
	"net/http"
)

const PORT_STR = ":8080"

func main() {
	// 生成一个16位的随机字符串作为管理员密码
	adminPassword := GenRandomSeq(16)
	log.Printf("Admin password: %s\n", adminPassword)

	// 创建一个管理员用户凭据结构体
	adminUserCreds := UserCreds{
		Username: "admin",
		Password: adminPassword,
		IsAdmin:  true,
	}

	// 初始化会话存储
	store := NewSessionStore()

	// 初始化用户数据库
	userDB := NewUserDB()

	// 锁定用户数据库以确保线程安全
	userDB.Lock()

	// 将管理员用户凭据添加到用户数据库中
	userDB.users["admin"] = adminUserCreds

	// 解锁用户数据库
	userDB.Unlock()

	// 创建一个认证结构体，包含管理员密码、会话存储和用户数据库
	auth := &Auth{
		AdminPassword: adminPassword,
		Store:         store,
		UserDB:        userDB,
	}

	// 注册HTTP处理器函数
	http.HandleFunc("/register", auth.RegisterHandler)
	http.HandleFunc("/login", auth.LoginHandler)
	http.HandleFunc("/logout", auth.LogoutHandler)
	http.HandleFunc("/run", auth.RequireAdmin(RunCommandHandler))

	// 打印服务器运行信息
	log.Printf("Server running on %s\n", PORT_STR)

	// 启动HTTP服务器并监听指定端口
	log.Fatal(http.ListenAndServe(PORT_STR, nil))
}

