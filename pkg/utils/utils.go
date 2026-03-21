package utils

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/ronincoder666/goim/pkg/xerror"
	"github.com/spf13/cast"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"net"
	"net/http"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
)

// MD5V MD5加密函数
func MD5V(str []byte) string {
	// 创建 MD5 哈希对象
	h := md5.New()
	// 写入待加密数据
	h.Write(str)
	// 计算并十六进制编码
	return hex.EncodeToString(h.Sum(nil))
}

// CheckPasswordLevel 检测密码是否符合规范 需要至少8位 并且需要包含数字和字母
// 密码强度必须为字⺟⼤⼩写+数字+符号，9位以上
func CheckPasswordLevel(ps string) int32 {
	level := int32(0)
	// 密码长度小于8位
	if len(ps) < 8 {
		return 0
	}
	num := `[0-9]{1}`
	a_z := `[a-z]{1}`
	A_Z := `[A-Z]{1}`
	symbol := `[!@#~$%^&*()+|_]{1}`
	// 检测密码是否符合数字规范
	if b, err := regexp.MatchString(num, ps); b && err == nil {
		level++
	}
	// 检测密码是否符合小写字母规范
	if b, err := regexp.MatchString(a_z, ps); b && err == nil {
		level++
	}
	// 检测密码是否符合大写字母规范
	if b, err := regexp.MatchString(A_Z, ps); b && err == nil {
		level++
	}
	// 检测密码是否符合符号规范
	if b, err := regexp.MatchString(symbol, ps); b && err == nil {
		level++
	}
	return level
}

// IsPhone 识别手机号码
// 手机号验证规则：^1[3-9]\d{9}$
// - 以1开头
// - 第二位是3-9
// - 后面跟9位数字
// - 总长度11位
func IsPhone(mobile string) bool {
	// 正则验证手机号
	result, _ := regexp.MatchString(`^(1[0-9][0-9]\d{4,8})$`, mobile)
	if result {
		return true
	} else {
		return false
	}
}

// IsEmail 识别邮箱
// 邮箱验证规则：\w+([-+.]\w+)*@\w+([-.]\w+)*\.\w+([-.]\w+)*
// - 用户名部分：字母数字下划线，可包含-+.
// - @符号分隔
// - 域名部分：多级域名支持
// - 顶级域名：字母数字下划线
func IsEmail(email string) bool {
	// 正则验证邮箱
	pattern := `\w+([-+.]\w+)*@\w+([-.]\w+)*\.\w+([-.]\w+)*` //匹配电子邮箱
	// 创建一个正则对象
	reg := regexp.MustCompile(pattern)
	// 匹配字符串
	return reg.MatchString(email)
}

// MakePwd 将密码的md5和uid进行md5
func MakePwd(pwd string, uid int64, isMd5 bool) string {
	// 密码md5
	if isMd5 == false {
		pwd = MD5V([]byte(pwd))
	}
	// 获取用户id
	strUid := strconv.FormatInt(uid, 8)
	// 合成密码
	return MD5V([]byte(pwd + strUid + "god17052709767"))
}

// FuncName 获取正在运行的函数名，方便调试
func FuncName() string {
	pc := make([]uintptr, 1)
	runtime.Callers(2, pc)
	f := runtime.FuncForPC(pc[0])
	funcs := strings.Split(f.Name(), "/")
	if len(funcs) > 0 {
		return funcs[len(funcs)-1]
	}
	return f.Name()
}

// Ip2binary 将ip转为二进制
func Ip2binary(ip string) string {
	// 拆分 ip
	str := strings.Split(ip, ".")
	var ipstr string
	for _, s := range str {
		// 转换为数字
		i, err := strconv.ParseUint(s, 10, 8)
		if err != nil {
			fmt.Println(err)
		}
		// 转换为二进制
		ipstr = ipstr + fmt.Sprintf("%08b", i)
	}
	return ipstr
}

// MatchIP 测试IP地址和地址端是否匹配 变量ip为字符串，例子"192.168.56.4" iprange为地址端"192.168.56.64/26"
func MatchIP(ip, iprange string) bool {
	ipb := Ip2binary(ip)
	//如果是 ip 段
	if strings.Contains(iprange, "/") {
		ipr := strings.Split(iprange, "/")
		masklen, err := strconv.ParseUint(ipr[1], 10, 32)
		if err != nil {
			return false
		}
		iprb := Ip2binary(ipr[0])
		return strings.EqualFold(ipb[0:masklen], iprb[0:masklen])
	} else {
		return ip == iprange
	}

}

// GetIP 获取真实的源ip
func GetIP(r *http.Request) (string, error) {
	ip := r.Header.Get("X-Real-IP")
	if net.ParseIP(ip) != nil {
		return ip, nil
	}
	ip = r.Header.Get("X-Forward-For")
	for _, i := range strings.Split(ip, ",") {
		if net.ParseIP(i) != nil {
			return i, nil
		}
	}
	ip = r.Header.Get("X-Forwarded-For")
	for _, i := range strings.Split(ip, ",") {
		if net.ParseIP(i) != nil {
			return i, nil
		}
	}

	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "", err
	}

	if net.ParseIP(ip) != nil {
		return ip, nil
	}

	return "", xerror.DefaultErr.AddMsg("no valid ip found")
}

// stack 获取调用栈信息
// skip: 跳过的调用层数（从调用stack的函数开始计算）
// len: 最大栈深度（0表示不限制深度）
func stack(skip int, len int) string {
	// 创建足够大的切片来存储程序计数器（PC）值
	// 每个PC值对应一个函数调用帧
	var pc = make([]uintptr, 20)
	// 获取当前goroutine的调用栈信息
	// skip+1: 跳过runtime.Callers和stack函数本身的调用帧
	// 返回实际获取到的调用帧数量
	n := runtime.Callers(skip+1, pc)
	// 如果指定了最大深度且实际帧数超过限制，则截断
	if len != 0 && n > len {
		n = len
	}
	// 初始化栈信息切片，预分配 n+1 的容量避免扩容
	var stacks = make([]string, 0, n+1)
	// 遍历所有获取到的调用帧
	for i := 0; i < n; i++ {
		// 根据PC值获取对应的函数信息
		// pc[i]-1: 调整PC值指向调用指令而不是下一条指令
		f := runtime.FuncForPC(pc[i] - 1)
		// 获取函数所在的文件名和行号
		file, line := f.FileLine(pc[i] - 1)
		// 格式化栈信息：文件名和行号
		s := fmt.Sprintf("[%s:%d]", file[0:], line)
		// 将格式化后的栈信息添加到切片中
		stacks = append(stacks, s)
	}
	// 用"--"连接所有栈信息，形成完整的调用链
	return strings.Join(stacks, "--")
}

// AnyToNullFloat64 any类型转为sql.NullFloat64
func AnyToNullFloat64(value interface{}) sql.NullFloat64 {
	if value == nil {
		return sql.NullFloat64{Valid: false}
	}

	switch v := value.(type) {
	case float64:
		return sql.NullFloat64{Float64: v, Valid: true}
	case float32:
		return sql.NullFloat64{Float64: float64(v), Valid: true}
	case int:
		return sql.NullFloat64{Float64: float64(v), Valid: true}
	case int32:
		return sql.NullFloat64{Float64: float64(v), Valid: true}
	case int64:
		return sql.NullFloat64{Float64: float64(v), Valid: true}
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return sql.NullFloat64{Float64: f, Valid: true}
		}
		return sql.NullFloat64{Valid: false}
	default:
		// 尝试通过反射或其他方式转换
		return sql.NullFloat64{Valid: false}
	}
}

// AnyToNullString any类型转为sql.NullString
func AnyToNullString(in any) sql.NullString {
	if in == nil || IsNil(in) {
		return sql.NullString{}
	}
	switch in.(type) {
	case string, []byte:
		str := cast.ToString(in)
		if len(str) == 0 {
			return sql.NullString{}
		}
		return sql.NullString{
			String: cast.ToString(in),
			Valid:  true,
		}
	case *wrapperspb.StringValue:
		v := in.(*wrapperspb.StringValue)
		if v == nil {
			return sql.NullString{}
		}
		return sql.NullString{
			String: v.Value,
			Valid:  true,
		}
	}
	str, err := json.Marshal(in)
	if err != nil {
		return sql.NullString{}
	}
	return sql.NullString{String: string(str), Valid: true}
}

// SqlNullStringToAny sql.NullString转为any
func SqlNullStringToAny(in sql.NullString, ret any) error {
	if in.Valid == false {
		return nil
	}
	err := json.Unmarshal([]byte(in.String), ret)
	return err
}

// SqlNullTimeToAny sql.NullTime转为any
func SqlNullTimeToAny(in sql.NullTime, ret any) error {
	if in.Valid == false {
		return nil
	}
	ret = in.Time
	return nil
}

// IsNil 判断是否为nil
func IsNil(i interface{}) bool {
	vi := reflect.ValueOf(i)
	if SliceIn(vi.Kind(), reflect.Ptr, reflect.Map, reflect.Slice, reflect.Chan) {
		return vi.IsNil()
	}
	return false
}

// Keys 获取 map 的所有键
func Keys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// CombineId 合并两个id
func CombineId(id1, id2 string) string {
	ids := []string{id1, id2}
	sort.Slice(ids, func(i, j int) bool {
		a, _ := strconv.ParseUint(ids[i], 0, 64)
		b, _ := strconv.ParseUint(ids[j], 0, 64)
		return a < b
	})
	return fmt.Sprintf("%s_%s", ids[0], ids[1])
}

var randID atomic.Uint32

// GenID 生成ID
func GenID(nodeID int64) string {
	var token = uint32(nodeID) & 0xff
	token += randID.Add(1) << 8 & 0xfff00
	logx.Infof("生成ID: %x", token)
	return fmt.Sprintf("%x", token)
}
