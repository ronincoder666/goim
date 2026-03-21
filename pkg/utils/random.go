package utils

import (
	"encoding/base64"
	"math/rand"
	"time"
)

var (
	digits    string = "0123456789"
	specials1 string = "=+=+//"
	specials2 string = "~=+%^*/()[]{}/!@#$?|"
	letter    string = "ABCDEFGHIJKLMNOPQRSTUVWXYZ" +
		"abcdefghijklmnopqrstuvwxyz"
	//密码强度
	strength = map[int]string{
		0: digits,
		1: digits + letter,
		2: digits + letter + specials1,
		3: digits + specials2 + letter,
		4: digits + specials2 + letter + specials2}
)

// Random 随机生成密码
// 参数 len 密码的长度
// 参数 level 密码的强度级别  0:包含数字和字母  1:包含数字字母和特殊字符
func Random(length int, level int) string {
	// 随机数
	rand.New(rand.NewSource(time.Now().UnixNano()))
	buf := make([]byte, length)
	str, ok := strength[level]
	if ok != true {
		panic("Random not support level")
	}
	for i := 0; i < length; i++ {
		// 随机生成一个字符
		buf[i] = str[rand.Intn(len(str))]
	}
	return string(buf)
}

// GetRandomBase64 获取随机base64字符串
func GetRandomBase64(length int) string {
	// 随机数
	rand.New(rand.NewSource(time.Now().UnixNano()))
	buf := make([]byte, length)
	for i := 0; i < length; i++ {
		buf[i] = byte(rand.Intn(255))
	}
	// 生成base64字符串
	return base64.StdEncoding.EncodeToString(buf)
}
