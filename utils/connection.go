package utils

import (
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"
)

// IsConnected 判断当前网络是否通
//
//	返回值:
//		- bool: true通 false不通
func IsConnected() bool {
	conn, err := net.DialTimeout("tcp", "baidu.com:443", 2*time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()
	return true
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
	cmd := exec.Command("ifstatus", "wan")
	out, err := cmd.CombinedOutput()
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

// EnableLabNet 是否切到实验室
func EnableLabNet(state bool) {
	var cmd *exec.Cmd
	if state {
		cmd = exec.Command("/usr/bin/proxy", "on")
		fmt.Println("实验室连接建立")
	} else {
		cmd = exec.Command("/usr/bin/proxy", "off")
		fmt.Println("实验室连接断开")
	}
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("命令执行失败：%v\n", err)
		return
	}
	fmt.Println(string(output))
}

var cst = time.FixedZone("CST", 8*3600)

// IfAlive 探测接口是否存活（2 次 ARP 失败判死，不判活）
func IfAlive() {
	failCount := 0
	labClosed := false
	for {
		up, status := IsWanUp()
		if up {
			cmd := exec.Command(
				"arping",
				"-I", "wan",
				"-c", "1",
				"-w", "1",
				status.Route[0].NextHop,
			)

			err := cmd.Run()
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
				exec.Command("ifup", "wan").Run()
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
