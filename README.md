# NetSwitch

无锡学院校园网自动认证守护进程，运行于 OpenWrt 路由器。

## 背景

无锡学院校园网在夜间定时断网：
- 周1-4、周日：**23:00** 断运营商网络，约 **23:45** 交换机断电
- 周5-6：**23:30** 断运营商网络
- 次日约 **6:20** 恢复上电

NetSwitch 自动完成校园网门户认证、连接监测和故障恢复，确保网络恢复后能第一时间抢回认证，全天保持校园网在线。

## 网络架构

```
路由器 (OpenWrt) ─── WAN (校园运营商: 中国移动)
                        认证: 10.1.99.100:801 门户
                        监测: ARP ping 网关
                        ARP 连续失败 → ifup wan 重启接口
```

仅一条网络路径：校园网 WAN。夜间断网时段（0:00 ~ 6:19）无网络可用。

## 全天运行时序

```
 0:00          6:20      6:59  7:00           24:00
  │             │          │     │              │
  ▼             ▼          ▼     ▼              ▼
 不检测        抢恢复     校园网  每5分钟保活认证 校园网
 (夜间断网)    每分钟检测  稳定   + 自动认证
```

| 时段 | 守护进程行为 |
|------|------------|
| 0:00 ~ 6:19 | 禁止检测（夜间断网，无可用网络） |
| 6:20 ~ 6:59 | 每分钟检测，抢恢复校园网认证 |
| 7:00 ~ 0:59 | 每 5 分钟检测 + 认证 |

## 核心逻辑

### tryConnect() 连接检测

```
1. IsWanUp()?  ─── 否 → "WAN 已下线"，直接返回（无需操作）
2. IsConnected()? ── 是 → "连接正常"，返回成功
3. WAN 在线但网络不通 → 校园网门户认证 Login()
4. 验证（每 500ms，最多 4 次）:连上即成功
```

### IfAlive() 后台监控（独立 goroutine，每秒循环）

```
1. WAN 在线 → ARP ping 网关
   ├─ 成功 → failCount 清零
   └─ 连续 2 次失败 → ifup wan 重启接口
2. 循环每秒
```

> 若系统缺少 `arping` 命令，NetSwitch 会自动跳过 ARP 监控，避免误判 WAN 下线。

### work() 重试机制

`work()` 调用 `tryConnect()`，最多重试 30 次。每次失败打印当前重试次数，全部失败后等待下次调度触发。

## 配置

账号密码与开关通过 **UCI 配置**（`/etc/config/netswitch`）管理，**无需修改源码**：

```
config main
	option enabled '0'          # 开关：1=启用自动认证，0=关闭
	option username ''          # 校园网账号
	option password ''          # 校园网密码
```

配置后程序会定时重读，**修改后最多 5 分钟内生效**（或重启服务立即生效）。

### LuCI 页面

安装后可在路由器管理页面 **「服务 → 校园网自动认证」** 中填写账号、密码、开关，并查看实时运行状态：

| 状态项 | 说明 |
|--------|------|
| 启用自动认证 | 当前开关状态 |
| WAN 口状态 | 上线 / 下线 |
| 网络连接 | 正常 / 断开 |
| 最近检查 | 最近一次检测时间 |
| 最近认证 | 最近一次认证结果 |

## 运行状态

NetSwitch 每次检查后把状态写入 `/tmp/netswitch.status`（JSON），供 LuCI 页面读取：

```json
{
  "enabled": false,
  "wan_up": true,
  "connected": true,
  "last_check": "2026-08-20 22:55:00",
  "last_auth": "网络正常,无需认证"
}
```

## 一键安装（ipk）

提供 OpenWrt/Kwrt `aarch64_cortex-a53` 的 ipk 安装包，一键安装：

```bash
# 在路由器上
opkg install netswitch_1.0.0_aarch64_cortex-a53.ipk
```

安装后自动完成：文件部署 → 权限修正 → 开机自启 → 启动服务 → LuCI 页面就位。

> **注意**：本固件（Kwrt）的 opkg 使用外层 gzip tar 格式的 ipk（内含 control.tar.gz + data.tar.gz），非标准 ar 格式。`packaging/build_ipk.py` 已按此格式构建。

### 重新打包

```bash
# 1. 交叉编译
GOOS=linux GOARCH=arm64 go build -o netswitch-arm64 .

# 2. 拷贝二进制到打包源
cp netswitch-arm64 packaging/data/usr/bin/netswitch

# 3. 构建 ipk
python3 packaging/build_ipk.py
```

## 编译与部署

```bash
# 编译 aarch64 (OpenWrt arm64)
GOOS=linux GOARCH=arm64 go build -o netswitch-arm64 .

# 或 MIPS (旧 OpenWrt)
GOOS=linux GOARCH=mipsle GOMIPS=softfloat go build -o netSwitch main.go
```

部署到 OpenWrt 设备后，需确保以下命令可用：
- `ifstatus` / `ifup` — OpenWrt netifd 接口管理
- `arping` — ARP 探测（可选，缺失时自动跳过 ARP 监控）

## 文件结构

```
main.go                  # 主守护进程：调度、认证逻辑、UCI 配置读取、状态输出
utils/
├── connection.go        # 连接检测、WAN 接口状态、ARP 监测
└── school-net.go        # 校园网门户认证（登录/注销）
luci/
└── netswitch/form.js    # LuCI 配置页面（账号/密码/开关 + 运行状态）
packaging/               # ipk 打包源
├── build_ipk.py         # ipk 构建脚本
├── control / postinst   # 包元数据与安装脚本
└── data/                # 待安装文件（二进制、配置、init、LuCI）
```
