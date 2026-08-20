package main

import (
	"encoding/json"
	"fmt"
	"network-switch/utils"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

// Status 运行状态,写入 /tmp/netswitch.status 供 LuCI 页面读取
type Status struct {
	Enabled   bool   `json:"enabled"`
	WanUp     bool   `json:"wan_up"`
	Connected bool   `json:"connected"`
	LastCheck string `json:"last_check"`
	LastAuth  string `json:"last_auth"`
}

var statusFile = "/tmp/netswitch.status"
var currentStatus = Status{}

// writeStatus 把当前状态写入状态文件
func writeStatus() {
	data, err := json.MarshalIndent(currentStatus, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(statusFile, data, 0644)
}

var cst = time.FixedZone("CST", 8*3600)

// Config 从 /etc/config/netswitch (uci) 读取的运行配置
type Config struct {
	Enabled  bool   // 开关:是否执行校园网自动认证
	Username string // 校园网账号
	Password string // 校园网密码
}

// uciGet 读取单个 uci 配置项,失败返回空串
func uciGet(path string) string {
	out, err := exec.Command("uci", "get", path).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// loadConfig 每次调用都重新读取 uci 配置,保证 LuCI 页面修改后立即生效
func loadConfig() *Config {
	return &Config{
		Enabled:  uciGet("netswitch.@main[0].enabled") == "1",
		Username: uciGet("netswitch.@main[0].username"),
		Password: uciGet("netswitch.@main[0].password"),
	}
}

func tryConnect(cfg *Config) bool {
	// 先判断wan口是否上线
	wanUp, wanStatus := utils.IsWanUp()
	currentStatus.WanUp = wanUp
	if !wanUp {
		fmt.Println("Wan口已经下线")
		currentStatus.LastAuth = "WAN 口下线"
		return true
	}
	// 判断当前连接是否接通
	if utils.IsConnected() {
		fmt.Println("连接正常")
		currentStatus.Connected = true
		currentStatus.LastAuth = "网络正常,无需认证"
		return true
	}
	currentStatus.Connected = false
	// 网络不通时,若开关关闭则跳过校园网认证
	if !cfg.Enabled {
		fmt.Println("校园网自动认证未开启(开关关闭),跳过认证")
		currentStatus.LastAuth = "网络断开,但认证开关已关闭"
		return false
	}
	// WAN 在线但网络不通，重新认证校园网
	if wanStatus != nil && len(wanStatus.IPv4Addresses) > 0 {
		sNet := &utils.SchoolNet{Username: cfg.Username, Password: cfg.Password}
		if sNet.Login(wanStatus) != nil {
			currentStatus.LastAuth = "校园网认证失败"
			return true
		}
		currentStatus.LastAuth = "校园网认证已发起"
	} else {
		fmt.Println("WAN口IP地址获取失败，跳过认证")
		currentStatus.LastAuth = "WAN 口 IP 获取失败"
		return false
	}
	// 缩短重试间隔，加快检测速度
	for i := 0; i <= 3; i++ {
		if utils.IsConnected() {
			fmt.Println("连接正常")
			currentStatus.Connected = true
			currentStatus.LastAuth = "认证后网络已恢复"
			return true
		} else {
			fmt.Println("暂未上线")
		}
		time.Sleep(500 * time.Millisecond)
	}
	return false
}
func work() {
	t := time.Now().In(cst)
	fmt.Println(t, "测试")
	currentStatus.LastCheck = t.Format("2006-01-02 15:04:05")
	cfg := loadConfig()
	currentStatus.Enabled = cfg.Enabled
	// 最多重试30次
	for j := 0; j < 30; j++ {
		if tryConnect(cfg) {
			break
		}
		fmt.Println("仍然没有连接上，重试中 ", j+1, "/30")
	}
	fmt.Println("本次连接彻底失败，等待下次调用")
	writeStatus()
}

func main() {
	// arping 缺失时跳过 WAN ARP 监控,避免误判 WAN 下线触发 ifup
	if _, err := exec.LookPath("arping"); err != nil {
		fmt.Println("未找到 arping 命令,已跳过 WAN ARP 监控")
	} else {
		go utils.IfAlive()
	}
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Println("\n收到退出信号，正在关闭...")
		os.Exit(0)
	}()
	fmt.Println("守护进程启动（按 Ctrl+C 退出）")
	work()
	for {
		now := time.Now().In(cst)
		hour, minute, second := now.Hour(), now.Minute(), now.Second()
		// ❌ 禁止执行时间段 0:00~6:19
		if (hour < 6) || (hour == 6 && minute < 20) {
			nextSecond := now.Add(time.Second).Truncate(time.Second)
			time.Sleep(time.Until(nextSecond))
			continue
		}
		shouldRun := false
		// ✅ 6:20 ～ 6:59 每分钟整点
		if hour == 6 && minute >= 20 && second == 0 {
			shouldRun = true
		}
		// ✅ 其他时间：每5分钟整点（秒=0）
		if !shouldRun && second == 0 && minute%5 == 0 {
			shouldRun = true
		}
		if shouldRun {
			work()
		}
		// 对齐到下一整秒，避免固定 sleep 跳过 second==0
		nextSecond := now.Add(time.Second).Truncate(time.Second)
		time.Sleep(time.Until(nextSecond))
	}
}
