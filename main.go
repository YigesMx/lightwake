package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// Config 配置结构
type DeviceConfig struct {
    Address      string `json:"address"`
    ViaInterface string `json:"via-interface,omitempty"`
}

type Config struct {
    Token   string                    `json:"token"`
    Devices map[string]DeviceConfig   `json:"devices"` // 设备名 -> 设备配置
}

// WakeResult 唤醒结果
type WakeResult struct {
    Success  bool   `json:"success"`
    Message  string `json:"message"`
    Device   string `json:"device,omitempty"`
    MAC      string `json:"mac,omitempty"`
    Interface string `json:"interface,omitempty"`
    Output   string `json:"output,omitempty"`
}

var (
	configPath string
	port       string
)

func init() {
	flag.StringVar(&configPath, "config", "/etc/lightwake/config.json", "配置文件路径")
	flag.StringVar(&port, "port", "8080", "HTTP 服务端口")
}

// loadConfig 动态加载配置文件
func loadConfig() (Config, error) {
	var config Config

	data, err := os.ReadFile(configPath)
	if err != nil {
		return config, fmt.Errorf("读取配置文件失败: %v", err)
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return config, fmt.Errorf("解析配置文件失败: %v", err)
	}

	return config, nil
}

// getToken 从请求中获取 token
func getToken(r *http.Request) string {
	// 支持两种方式传递 token:
	// 1. URL 参数: ?token=xxx
	// 2. Authorization header: Bearer xxx
	if token := r.URL.Query().Get("token"); token != "" {
		return strings.TrimSpace(token)
	}
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	}
	return ""
}

// authenticate 验证 token（即时读取配置）
// 当配置文件中 token 为空字符串时，跳过验证
func authenticate(r *http.Request) (bool, error) {
	config, err := loadConfig()
	if err != nil {
		return false, err
	}

	configToken := strings.TrimSpace(config.Token)

	// 如果配置中 token 为空，跳过验证
	if configToken == "" {
		return true, nil
	}

	requestToken := getToken(r)
	return requestToken != "" && requestToken == configToken, nil
}

// isValidMAC 验证 MAC 地址格式
// 支持格式: XX:XX:XX:XX:XX:XX, XX-XX-XX-XX-XX-XX, XXXX.XXXX.XXXX
func isValidMAC(mac string) bool {
	// 常见 MAC 地址格式的正则表达式
	// 格式1: XX:XX:XX:XX:XX:XX 或 XX-XX-XX-XX-XX-XX
	pattern1 := regexp.MustCompile(`^([0-9A-Fa-f]{2}[:-]){5}([0-9A-Fa-f]{2})$`)
	// 格式2: XXXX.XXXX.XXXX (Cisco 格式)
	pattern2 := regexp.MustCompile(`^([0-9A-Fa-f]{4}\.){2}([0-9A-Fa-f]{4})$`)

	return pattern1.MatchString(mac) || pattern2.MatchString(mac)
}

// wakeDevice 调用 etherwake 唤醒设备
func wakeDevice(mac string, iface string) WakeResult {
	// 验证 MAC 地址格式
	mac = strings.TrimSpace(mac)
	if mac == "" {
		return WakeResult{
			Success: false,
			Message: "MAC 地址不能为空",
		}
	}

	// 验证 MAC 地址格式
	if !isValidMAC(mac) {
		return WakeResult{
			Success: false,
			Message: fmt.Sprintf("无效的 MAC 地址格式: %s (支持的格式: XX:XX:XX:XX:XX:XX, XX-XX-XX-XX-XX-XX, XXXX.XXXX.XXXX)", mac),
			MAC:     mac,
		}
	}

	// 构建 etherwake 命令
	var args []string
	if iface != "" {
		args = []string{"-i", iface, mac}
	} else {
		args = []string{mac}
	}

	cmd := exec.Command("etherwake", args...)
	output, err := cmd.CombinedOutput()

	if err != nil {
		return WakeResult{
			Success: false,
			Message: fmt.Sprintf("执行 etherwake 失败: %v", err),
			MAC:     mac,
			Interface: iface,
			Output: string(output),
		}
	}

	return WakeResult{
		Success: true,
		Message: "唤醒命令已发送",
		MAC:     mac,
		Interface: iface,
		Output: string(output),
	}
}

// handleWakeByDeviceName 根据设备名唤醒
func handleWakeByDeviceName(w http.ResponseWriter, r *http.Request) {
	// 即时验证 token
	authOk, err := authenticate(r)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, WakeResult{
			Success: false,
			Message: err.Error(),
		})
		return
	}
	if !authOk {
		respondJSON(w, http.StatusUnauthorized, WakeResult{
			Success: false,
			Message: "身份验证失败",
		})
		return
	}

	deviceName := r.URL.Query().Get("name")
	if deviceName == "" {
		respondJSON(w, http.StatusBadRequest, WakeResult{
			Success: false,
			Message: "缺少 name 参数",
		})
		return
	}

	// 即时加载配置查找设备
	config, err := loadConfig()
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, WakeResult{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	deviceConfig, exists := config.Devices[deviceName]
	if !exists {
		respondJSON(w, http.StatusNotFound, WakeResult{
			Success: false,
			Message: fmt.Sprintf("设备 '%s' 未找到", deviceName),
			Device:  deviceName,
		})
		return
	}

	result := wakeDevice(deviceConfig.Address, deviceConfig.ViaInterface)
	result.Device = deviceName
	respondJSON(w, http.StatusOK, result)
}

// handleWakeByMAC 根据 MAC 地址唤醒
func handleWakeByMAC(w http.ResponseWriter, r *http.Request) {
	// 即时验证 token
	authOk, err := authenticate(r)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, WakeResult{
			Success: false,
			Message: err.Error(),
		})
		return
	}
	if !authOk {
		respondJSON(w, http.StatusUnauthorized, WakeResult{
			Success: false,
			Message: "身份验证失败",
		})
		return
	}

	mac := r.URL.Query().Get("address")
	if mac == "" {
		respondJSON(w, http.StatusBadRequest, WakeResult{
			Success: false,
			Message: "缺少 address 参数",
		})
		return
	}

	iface := r.URL.Query().Get("via")
	result := wakeDevice(mac, iface)
	respondJSON(w, http.StatusOK, result)
}

// handleWakeAll 唤醒所有设备
func handleWakeAll(w http.ResponseWriter, r *http.Request) {
	// 即时验证 token
	authOk, err := authenticate(r)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, WakeResult{
			Success: false,
			Message: err.Error(),
		})
		return
	}
	if !authOk {
		respondJSON(w, http.StatusUnauthorized, WakeResult{
			Success: false,
			Message: "身份验证失败",
		})
		return
	}

	// 即时加载配置获取所有设备
	config, err := loadConfig()
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, WakeResult{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	results := make(map[string]WakeResult)
	successCount := 0
	failCount := 0

	for deviceName, deviceConfig := range config.Devices {
		result := wakeDevice(deviceConfig.Address, deviceConfig.ViaInterface)
		result.Device = deviceName
		results[deviceName] = result
		if result.Success {
			successCount++
		} else {
			failCount++
		}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("唤醒完成: 成功 %d, 失败 %d", successCount, failCount),
		"results": results,
	})
}

// respondJSON 返回 JSON 响应
func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// healthCheck 健康检查端点
func healthCheck(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"service": "lightwake",
	})
}

func main() {
	flag.Parse()

	log.Printf("配置文件: %s", configPath)
	log.Printf("服务启动，配置将在首次请求时加载")
	log.Printf("监听端口: %s", port)

	// 注册路由
	http.HandleFunc("/device", handleWakeByDeviceName)
	http.HandleFunc("/mac", handleWakeByMAC)
	http.HandleFunc("/all", handleWakeAll)
	http.HandleFunc("/health", healthCheck)

	// 启动服务器
	log.Printf("服务器启动在端口 %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
