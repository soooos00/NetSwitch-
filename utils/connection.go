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
	conn, err := net.DialTimeout("tcp", "www.baidu.com:443", 2*time.Second)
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
		cmd = exec.Command("/etc/init.d/shadowsocksr", "start")
		fmt.Println("实验室连接建立")
	} else {
		cmd = exec.Command("/etc/init.d/shadowsocksr", "stop")
		fmt.Println("实验室连接断开")
	}
	_ = cmd.Run()
}
