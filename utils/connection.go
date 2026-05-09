package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

// 并行测试多个目标，只要一个通就算网络正常
func testConnection(target string, result chan<- bool) {
	conn, err := net.DialTimeout("tcp", target, 1500*time.Millisecond)
	if err == nil {
		conn.Close()
		result <- true
		return
	}
	result <- false
}

// IsConnected 判断当前网络是否通
// 多目标并行检测降低误判率，1.5秒超时，只要1个目标通就算通
//
//	返回值:
//		- bool: true通 false不通
func IsConnected() bool {
	targets := []string{
		"baidu.com:443",
		"qq.com:443",
		"180.101.50.242:443",  // baidu ip
		"203.205.251.134:443", // qq ip
	}

	result := make(chan bool, len(targets))
	for _, target := range targets {
		go testConnection(target, result)
	}

	// 等待第一个成功的响应，或者全部失败
	successCount := 0
	failCount := 0
	for i := 0; i < len(targets); i++ {
		select {
		case res := <-result:
			if res {
				successCount++
				// 只要有2个成功就立即返回，不用等全部结果
				if successCount >= 2 {
					return true
				}
			} else {
				failCount++
			}
		case <-time.After(1600 * time.Millisecond):
			// 超时处理
			return successCount >= 1
		}
	}
	return successCount >= 1
}

type WanStatus struct {
	IPv4Addresses []struct {
		Address string `json:"address"`
		Mask    int    `json:"mask"`
	} `json:"ipv4-address"`
	Route []struct {
		NextHop string `json:"nexthop"`
	} `json:"route"`
}

// IsWanUp 判断当前Wan是否已经连接
//
// 核心就是去判断 ifstatus wan 是否存在 ipv4-address
// 返回值:
//   - bool true 上线 false 下线
func IsWanUp() (bool, *WanStatus) {
	out, err := execCommandWithTimeout(2*time.Second, "ifstatus", "wan")
	if err != nil {
		return false, nil
	}
	res := string(out)
	wanStatus := &WanStatus{}
	if !strings.Contains(res, "ipv4-address") {
		return false, nil
	}
	_ = json.Unmarshal([]byte(res), &wanStatus)
	return true, wanStatus
}

// IsWGUp 判断 WireGuard 接口是否已启用
func IsWGUp() bool {
	out, err := execCommandWithTimeout(2*time.Second, "ip", "link", "show", "wg")
	if err != nil {
		return false
	}
	// 典型输出: "wg: <POINTOPOINT,NOARP,UP,LOWER_UP>"
	return strings.Contains(string(out), ",UP,")
}

// EnableLabNet 是否切到实验室
func EnableLabNet(state bool) {
	// 先检查proxy命令是否存在
	if _, err := os.Stat("/usr/bin/proxy"); os.IsNotExist(err) {
		fmt.Println("警告：/usr/bin/proxy 命令不存在，跳过实验室网络切换")
		return
	}

	var args []string
	if state {
		args = []string{"on"}
		fmt.Println("实验室连接建立")
	} else {
		args = []string{"off"}
		fmt.Println("实验室连接断开")
	}
	// 延长超时时间到10秒，避免执行时间过长被kill
	output, err := execCommandWithTimeout(10*time.Second, "/usr/bin/proxy", args...)
	if err != nil {
		fmt.Printf("命令执行失败：%v，输出：%s\n", err, string(output))
		return
	}
	fmt.Println(string(output))
}

var cst = time.FixedZone("CST", 8*3600)

// 执行带超时的系统命令
func execCommandWithTimeout(timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

// IfAlive 探测接口是否存活（2 次 ARP 失败判死，不判活）
func IfAlive() {
	failCount := 0
	labClosed := false
	for {
		up, status := IsWanUp()
		if up && status != nil && len(status.Route) > 0 {
			_, err := execCommandWithTimeout(2*time.Second,
				"arping",
				"-I", "wan",
				"-c", "1",
				"-w", "1",
				status.Route[0].NextHop,
			)
			if err != nil {
				failCount++
			} else {
				// 只要成功一次，清零
				failCount = 0
				labClosed = false
			}

			if failCount >= 2 {
				fmt.Println("interface接口探测: WAN口下线（ARP 连续失败）")
				EnableLabNet(false)
				_, _ = execCommandWithTimeout(15*time.Second, "ifup", "wan") // ifup执行需要较长时间
				labClosed = true
				// 防止重复触发
				failCount = 0
			}
		} else {
			if !labClosed {
				EnableLabNet(false)
				labClosed = true
			}
		}
		_, _ = net.DialTimeout("tcp", "192.168.0.1:8080", 1*time.Second)
		time.Sleep(1 * time.Second)
	}
}
