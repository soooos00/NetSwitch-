package utils

import (
	"fmt"
	"net/http"
	"time"
)

type SchoolNet struct {
	Username string
	Password string
}

// Login 校园网登录
//
// 参数：
//   - ip 当前设备ip
func (s *SchoolNet) Login(wan *WanStatus) error {
	url := "http://10.1.99.100:801/eportal/portal/login?callback=dr1005&login_method=1&user_account=%2C0%2C" + s.Username +
		"%40cmcc&user_password=" + s.Password +
		"&wlan_user_ip=" + wan.IPv4Addresses[0].Address +
		"&wlan_user_ipv6=&wlan_user_mac=000000000000&wlan_ac_ip=&wlan_ac_name=&jsVersion=4.1.3&terminal_type=1&lang=zh-cn&v=8917&lang=zh"

	client := &http.Client{
		Timeout: 3 * time.Second, // 设置3秒超时，避免无限等待
	}
	_, err := client.Get(url)
	if err != nil {
		fmt.Println("Login出错:", err)
		return err
	}
	fmt.Println("设备校园网登录成功")
	return nil
}

// Logout 校园网注销
func (s *SchoolNet) Logout() error {
	url := "http://10.1.99.100:801/eportal/portal/mac/unbind?callback=dr1002&user_account=" + s.Username

	client := &http.Client{
		Timeout: 3 * time.Second, // 设置3秒超时
	}
	_, err := client.Get(url)
	if err != nil {
		fmt.Println("Logout出错:", err)
		return err
	}
	fmt.Println("设备校园网注销成功")
	return nil
}
