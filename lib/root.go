package lib

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"sort"
	"strconv"
	"strings"
)

// ValidatePort 校验端口号是否为合法的 1-65535 整数
func ValidatePort(port string) bool {
	if port == "" || strings.TrimSpace(port) != port {
		return false
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return false
	}
	return strconv.Itoa(n) == port
}

// CheckPortOnHost 检查指定监听地址的端口是否可用，可用-true 不可用-false
func CheckPortOnHost(hostIP, port string) bool {
	if !ValidatePort(port) {
		return false
	}
	addr := net.JoinHostPort(hostIP, port)
	if hostIP == "" || hostIP == "0.0.0.0" {
		addr = ":" + port
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return false
	}
	defer listener.Close()
	return true
}

// CheckPort 检查端口是否可用，可用-true 不可用-false
func CheckPort(port string) bool {
	return CheckPortOnHost("", port)
}

// GenerateBackendPath 生成随机的后端安全路径（如 /a3f9c281b4e07d6512f8）
func GenerateBackendPath() string {
	b := make([]byte, 10)
	if _, err := rand.Read(b); err != nil {
		PrintError("Failed to generate random backend path:", err)
	}
	return "/" + hex.EncodeToString(b)
}

// NormalizeBackendPath 规范化后端路径；为空或 auto 时自动生成随机路径
func NormalizeBackendPath(path string) string {
	p := strings.TrimSpace(path)
	if p == "" || strings.EqualFold(p, "auto") {
		return GenerateBackendPath()
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if len(p) > 1 {
		p = strings.TrimRight(p, "/")
		if p == "" {
			p = "/"
		}
	}
	return p
}

// ValidateEnvEntry 校验单个 -e 参数格式（KEY=VALUE，且 KEY 不可为空或包含空白字符）
func ValidateEnvEntry(entry string) error {
	parts := strings.SplitN(entry, "=", 2)
	if len(parts) != 2 || parts[0] == "" || strings.ContainsAny(parts[0], " \t\r\n") {
		return errors.New("Invalid env format (expected KEY=VALUE): " + entry)
	}
	return nil
}

// ValidateEnvEntries 校验 -e 参数格式（KEY=VALUE）
func ValidateEnvEntries(entries []string) {
	for _, entry := range entries {
		if err := ValidateEnvEntry(entry); err != nil {
			PrintError(err.Error(), nil)
		}
	}
}

// ExtractEnvKey 从环境变量列表中提取并移除指定 key，返回最后一个匹配值
func ExtractEnvKey(entries []string, key string) (string, bool, []string) {
	var val string
	found := false
	rest := make([]string, 0, len(entries))
	prefix := key + "="
	for _, entry := range entries {
		if strings.HasPrefix(entry, prefix) {
			val = strings.TrimPrefix(entry, prefix)
			found = true
			continue
		}
		rest = append(rest, entry)
	}
	return val, found, rest
}

// MergeEnv 合并基础环境变量与覆盖项；覆盖项值为空（KEY=）时移除该变量
func MergeEnv(base []string, overrides []string) []string {
	m := make(map[string]string)
	for _, entry := range base {
		parts := strings.SplitN(entry, "=", 2)
		if len(parts) == 2 && parts[0] != "" {
			m[parts[0]] = parts[1]
		}
	}
	for _, entry := range overrides {
		parts := strings.SplitN(entry, "=", 2)
		if len(parts) != 2 || parts[0] == "" {
			continue
		}
		if parts[1] == "" {
			delete(m, parts[0])
		} else {
			m[parts[0]] = parts[1]
		}
	}
	result := make([]string, 0, len(m))
	for k, v := range m {
		result = append(result, k+"="+v)
	}
	sort.Strings(result)
	return result
}

// EnvEqual 比较两组环境变量是否完全一致
func EnvEqual(a, b []string) bool {
	sa := MergeEnv(a, nil)
	sb := MergeEnv(b, nil)
	if len(sa) != len(sb) {
		return false
	}
	for i := range sa {
		if sa[i] != sb[i] {
			return false
		}
	}
	return true
}
