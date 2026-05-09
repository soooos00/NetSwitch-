package main

import (
	"fmt"
	"network-switch/utils"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var cst = time.FixedZone("CST", 8*3600)

// 构建认证信息
var sNet = &utils.SchoolNet{
	Username: "",
	Password: "",
}

// 获取网络切换阈值时间点
func getSwitchThreshold() (int, int) {
	now := time.Now().In(cst)
	weekday := now.Weekday()
	// 周1-4、周日: 23:00切换; 周5-6: 23:30切换
	if weekday >= time.Monday && weekday <= time.Thursday || weekday == time.Sunday {
		return 23, 0
	}
	return 23, 30
}

// 判断是否在切换窗口内
func isInSwitchWindow() bool {
	now := time.Now().In(cst)
	thresholdHour, thresholdMin := getSwitchThreshold()
	currentMin := now.Hour()*60 + now.Minute()
	thresholdTotal := thresholdHour*60 + thresholdMin
	return currentMin == thresholdTotal
}

// 判断是否已经过了切换时间
func isAfterSwitchTime() bool {
	now := time.Now().In(cst)
	thresholdHour, thresholdMin := getSwitchThreshold()
	currentMin := now.Hour()*60 + now.Minute()
	thresholdTotal := thresholdHour*60 + thresholdMin
	return currentMin >= thresholdTotal-1 // 提前1分钟进入切换逻辑
}

// 预执行 proxy on：周1-4、周日晚22:59；周5-6晚23:29
// 使用窗口+防重复flag，避免因 work() 阻塞导致跳过整秒
var preEnableDone bool

func shouldPreEnableLabNet() bool {
	now := time.Now().In(cst)
	weekday := now.Weekday()
	hour, minute, second := now.Hour(), now.Minute(), now.Second()

	targetHour, targetMinute := 22, 59
	if weekday == time.Friday || weekday == time.Saturday {
		targetHour, targetMinute = 23, 29
	}

	if hour != targetHour || minute != targetMinute {
		preEnableDone = false
		return false
	}
	if !preEnableDone && second <= 2 {
		preEnableDone = true
		return true
	}
	return false
}

func tryConnect() bool {
	// WG 接口已启用 = 实验室网络已建立 = 认为已连接
	if utils.IsWGUp() {
		fmt.Println("WireGuard 接口已启用，实验室网络连接正常")
		return true
	}
	// 先判断wan口是否上线
	wanUp, wanStatus := utils.IsWanUp()
	if !wanUp {
		fmt.Println("Wan口已经下线")
		return true
	}
	// 判断当前连接是否接通
	if utils.IsConnected() {
		fmt.Println("连接正常")
		return true
	}

	now := time.Now().In(cst)
	thresholdHour, thresholdMin := getSwitchThreshold()
	fmt.Printf("当前时间: %02d:%02d, 切换阈值: %02d:%02d\n", now.Hour(), now.Minute(), thresholdHour, thresholdMin)

	if isAfterSwitchTime() {
		// 已到切换时间，切到实验室，断掉认证
		fmt.Println("已达断网时间 切到实验室 断掉认证")
		utils.EnableLabNet(true)
		if sNet.Logout() != nil {
			return true
		}
	} else {
		// 未到断网时间，关掉实验室，去验证
		fmt.Println("未到断网时间 断开实验室 认证校园网")
		utils.EnableLabNet(false)
		if wanStatus != nil && len(wanStatus.IPv4Addresses) > 0 {
			if sNet.Login(wanStatus) != nil {
				return true
			}
		} else {
			fmt.Println("WAN口IP地址获取失败，跳过认证")
			return false
		}
	}
	// 缩短重试间隔，加快检测速度
	for i := 0; i <= 3; i++ {
		if utils.IsWGUp() || utils.IsConnected() {
			fmt.Println("连接正常")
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
	// 最多重试30次
	for j := 0; j < 30; j++ {
		if tryConnect() {
			return
		}
		fmt.Println("仍然没有连接上，重试中 ", j+1, "/30")
	}
	fmt.Println("本次连接彻底失败，等待下次调用")
}

func main() {
	go utils.IfAlive()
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
		// ❌ 禁止执行时间段
		if (hour >= 1 && hour < 6) || (hour == 6 && minute < 20) {
			nextSecond := now.Add(time.Second).Truncate(time.Second)
			time.Sleep(time.Until(nextSecond))
			continue
		}
		// 预执行 proxy on，提前切网
		if shouldPreEnableLabNet() {
			fmt.Println("到达预切换时间，提前开启实验室网络")
			utils.EnableLabNet(true)
			_ = sNet.Logout()
		}
		shouldRun := false
		// ✅ 6:20 ～ 6:59 每分钟整点
		if hour == 6 && minute >= 20 && second == 0 {
			shouldRun = true
		}
		// ✅ 切换窗口内每秒尝试
		if isInSwitchWindow() {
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
