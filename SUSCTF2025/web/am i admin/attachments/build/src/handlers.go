package main

import (
	"encoding/json"
	"net/http"
	"os/exec"
)

type RunCommandReq struct {
	Cmd  string   `json:"cmd"`
	Args []string `json:"args"`
}

// 一个HTTP处理器函数，用于处理 /run 路径的请求。参数 w http.ResponseWriter 用于响应客户端的请求。参数 r *http.Request 包含了客户端的请求信息。
func RunCommandHandler(w http.ResponseWriter, r *http.Request) {
	// 使用 json.NewDecoder 解码请求体中的 JSON 数据到 RunCommandReq 结构体 body 中。
	var body RunCommandReq
	json.NewDecoder(r.Body).Decode(&body)
	// 使用 exec.Command 运行指定的命令，并获取命令的输出和错误信息。
	out, err := exec.Command(body.Cmd, body.Args...).CombinedOutput()
	// 构造一个响应数据结构，包含命令的输出和错误信息。
	resp := map[string]string{
		"output": string(out),
	}
	if err != nil {
		resp["error"] = err.Error()
	}
	// 使用 json.NewEncoder 将响应数据结构编码为 JSON 格式，并写入到响应体中。
	json.NewEncoder(w).Encode(resp)
}
