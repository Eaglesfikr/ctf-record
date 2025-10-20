package main

import (
	"crypto/rand"
	"encoding/base64"
)

func GenRandomSeq(length int) string {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		panic(err)
	}
	return base64.URLEncoding.EncodeToString(b)[:length]
}
// func GenRandomSeq(length int) string: 定义了一个名为 GenRandomSeq 的函数，它接受一个整数参数 length，表示生成的随机字符串的长度，并返回一个字符串。
// b := make([]byte, length): 创建一个长度为 length 的字节切片 b。
// _, err := rand.Read(b): 使用 crypto/rand 包中的 Read 函数将随机字节填充到字节切片 b 中。rand.Read 会返回填充的字节数和一个错误对象。这里只关心错误对象 err。
// if err != nil { panic(err) }: 如果 rand.Read 函数返回了一个错误（即 err 不为 nil），则使用 panic 函数终止程序并打印错误信息。
// return base64.URLEncoding.EncodeToString(b)[:length]: 使用 base64.URLEncoding 对字节切片 b 进行 URL 安全的 Base64 编码。然后，使用 [:length] 截取编码后的字符串，使其长度正好等于传入的 length 参数。这样可以确保返回的字符串长度与预期一致。
