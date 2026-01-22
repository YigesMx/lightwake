# LightWake

轻量级的 Wake-on-LAN HTTP 服务，专为 OpenWrt 设计。

## 功能特性

- 通过 HTTP 请求远程唤醒设备
- Token 身份验证保护（可配置为禁用）
- 支持按设备名或 MAC 地址唤醒
- 支持批量唤醒所有设备
- 支持指定网络接口发送 Wake-on-LAN 数据包
- 动态读取配置，无需重启服务
- 跨平台编译支持多种架构
- 自定义端口支持

## 快速开始

### 本地编译（开发）

```bash
go build -o lightwake
./lightwake -config config.example.json -port 8080
```

### 交叉编译为 OpenWrt 二进制

```bash
# AMD64 (x86_64 设备)
make build-amd64

# ARM64 (现代 OpenWrt 路由器)
make build-arm64

# ARMv7 (Raspberry Pi 2/3/4)
make build-armv7

# MIPS (老款路由器)
make build-mips

# MIPSLE (小端序 MIPS)
make build-mipsle

# 构建所有架构
make build-all
```

## OpenWrt 安装

### 准备配置文件

在安装之前，需要先准备配置文件和 init 脚本：

#### 1. 配置文件 (config.json)

```bash
# 复制示例配置
cp config.example.json config.json

# 编辑配置
vi config.json
```

配置文件内容：
```json
{
  "token": "your-secret-token-here",
  "devices": {
    "desktop": {
      "address": "00:11:22:33:44:55",
      "via-interface": "br-lan"
    },
    "server": {
      "address": "AA:BB:CC:DD:EE:FF"
    }
  }
}
```

**配置说明**：
- `address`: 设备的 MAC 地址（必填）
- `via-interface`: 发送 Wake-on-LAN 数据包的网络接口（可选）
  - 如果不指定，etherwake 会使用默认接口
  - 常见接口：`br-lan`（网桥）、`eth0`、`eth1` 等
  - 多网卡或多网桥环境建议明确指定

**关于 Token 配置**：
- 如果 `token` 设置为非空字符串：所有请求必须提供正确的 token 才能访问
- 如果 `token` 设置为空字符串 `""` 或省略：跳过身份验证，任何人都可以访问

#### 2. Init 脚本 (lightwake.init) - 可选

```bash
# 如果需要自定义端口等配置
cp lightwake.example.init lightwake.init

# 编辑 init 脚本
vi lightwake.init
```

在 init 脚本中可以修改：
- 默认端口（第 13 行：`PORT=${PORT:-8080}`）

**注意**：如果不需要自定义端口，可以跳过此步骤，安装脚本会使用默认配置。

### 方式 1：使用自动安装脚本（推荐）

自动安装脚本会编译、上传并配置 LightWake，只需输入一次密码：

```bash
# 基本用法（默认 amd64 架构，路由器地址 192.168.1.1）
sh install.sh

# 指定架构
sh install.sh mipsle

# 同时指定架构和路由器地址
sh install.sh arm64 root@192.168.1.100
```

**前置条件**：
- 必须先创建 `config.json`（见上方"准备配置文件"）
- 能 SSH 连接到路由器（`ssh root@192.168.1.1`）
- 如果没有配置 SSH 密钥，需要先配置：
  ```bash
  ssh-copy-id root@192.168.1.1
  ```

**脚本会自动完成**：
1. 检查配置文件是否存在
2. 根据架构编译程序
3. 上传所有文件（单次 SCP 传输）
4. 安装 etherwake
5. 安装并配置服务
6. 使用你准备的 config.json

### 方式 2：手动安装

#### 1. 确定架构

查看你的 OpenWrt 架构：
```bash
opkg print-architecture | grep arch
```

常见架构：
- `x86_64` / `amd64` → 使用 `make build-amd64`
- `aarch64` → 使用 `make build-arm64`
- `arm_cortex-a7_vfpv5` → 使用 `make build-armv7`
- `mips` → 使用 `make build-mips`
- `mipsel` → 使用 `make build-mipsle`

#### 2. 准备配置文件

```bash
# 复制并编辑配置文件
cp config.example.json config.json
vi config.json

# 可选：复制并编辑 init 脚本（如需自定义端口）
cp lightwake.example.init lightwake.init
vi lightwake.init
```

#### 3. 编译并上传

```bash
# 编译（以 ARM64 为例）
make build-arm64

# 上传到 OpenWrt（使用自定义的文件，如果有的话）
INIT_FILE="lightwake.init"
[ ! -f "$INIT_FILE" ] && INIT_FILE="lightwake.example.init"
scp build/lightwake-linux-arm64 "$INIT_FILE" config.json root@192.168.1.1:/tmp/
```

#### 4. 在 OpenWrt 上安装

SSH 登录到路由器：

```bash
# 安装 etherwake（如果还没安装）
opkg update
opkg install etherwake

# 创建必要目录
mkdir -p /etc/lightwake
mkdir -p /usr/bin

# 复制程序
cp /tmp/lightwake-linux-arm64 /usr/bin/lightwake
chmod +x /usr/bin/lightwake

# 复制 init 脚本
cp /tmp/lightwake.init /etc/init.d/lightwake
chmod +x /etc/init.d/lightwake

# 复制配置文件
cp /tmp/config.json /etc/lightwake/config.json
```

#### 5. 配置端口（可选）

如果需要在安装后修改端口，有两种方式：

**方式 1：通过环境变量**
```bash
# 编辑 init 脚本，在文件开头添加
vi /etc/init.d/lightwake
# 修改第 13 行: PORT=${PORT:-9000}
```

**方式 2：通过 UCI 配置**
```bash
# 创建 UCI 配置文件
cat > /etc/config/lightwake << EOF
config lightwake 'lightwake'
    option port '9000'
EOF

# 重启服务
/etc/init.d/lightwake restart
```

#### 6. 启动服务

```bash
# 启用并启动服务
/etc/init.d/lightwake enable
/etc/init.d/lightwake start

# 查看状态
/etc/init.d/lightwake status

# 查看日志
logread | grep lightwake
```

### 认证方式

Token 可以通过两种方式传递：
1. URL 参数: `?token=your-token`
2. Authorization Header: `Authorization: Bearer your-token`

**注意**：如果配置文件中 `token` 为空字符串，可以省略 `token` 参数，服务将跳过身份验证。

### API 端点

#### 1. 按设备名唤醒
```bash
curl "http://192.168.1.1:8080/device?name=desktop&token=your-token"
# 如果 token 为空，可以省略 &token 参数：
# curl "http://192.168.1.1:8080/device?name=desktop"
```

响应：
```json
{
  "success": true,
  "message": "唤醒命令已发送",
  "device": "desktop",
  "mac": "00:11:22:33:44:55",
  "interface": "br-lan",
  "output": "..."
}
```

#### 2. 按 MAC 地址唤醒
```bash
# 基本用法
curl "http://192.168.1.1:8080/mac?address=00:11:22:33:44:55&token=your-token"

# 指定网络接口
curl "http://192.168.1.1:8080/mac?address=00:11:22:33:44:55&via=br-lan&token=your-token"
```

参数说明：
- `address`: MAC 地址（必填）
- `via`: 网络接口名称（可选），如 `br-lan`、`eth0` 等
- `token`: 认证令牌（如果配置中 token 非空）

#### 3. 唤醒所有设备
```bash
curl "http://192.168.1.1:8080/all?token=your-token"
```

响应：
```json
{
  "success": true,
  "message": "唤醒完成: 成功 2, 失败 0",
  "results": {
    "desktop": {
      "success": true,
      "message": "唤醒命令已发送",
      "device": "desktop",
      "mac": "00:11:22:33:44:55",
      "interface": "br-lan"
    },
    "server": {
      "success": true,
      "message": "唤醒命令已发送",
      "device": "server",
      "mac": "AA:BB:CC:DD:EE:FF"
    }
  }
}
```

#### 4. 健康检查
```bash
curl "http://192.168.1.1:8080/health"
```

响应：
```json
{
  "status": "ok",
  "service": "lightwake"
}
```

## 配置管理

配置文件是动态加载的，每次请求都会重新读取配置。修改配置后无需重启服务：

```bash
# 编辑配置
vi /etc/lightwake/config.json

# 服务会自动使用新配置（下次请求时生效）
```

修改端口后需要重启服务：
```bash
/etc/init.d/lightwake restart
```

## 服务管理

```bash
# 启动服务
/etc/init.d/lightwake start

# 停止服务
/etc/init.d/lightwake stop

# 重启服务
/etc/init.d/lightwake restart

# 重新加载配置
/etc/init.d/lightwake reload

# 启用开机自启
/etc/init.d/lightwake enable

# 禁用开机自启
/etc/init.d/lightwake disable

# 查看状态
/etc/init.d/lightwake status
```

## 故障排查

### 服务无法启动

1. 检查配置文件语法：
   ```bash
   json.Parser < /etc/lightwake/config.json
   ```

2. 检查 etherwake 是否安装：
   ```bash
   which etherwake
   ```

3. 查看日志：
   ```bash
   logread -e lightwake
   ```

### 唤醒失败

1. 确认目标设备已启用 Wake-on-LAN
2. 确认路由器和目标设备在同一网络
3. 检查 MAC 地址格式是否正确（支持 `XX:XX:XX:XX:XX:XX`、`XX-XX-XX-XX-XX-XX`、`XXXX.XXXX.XXXX` 格式）

## 安全建议

1. **使用强 token**：建议使用至少 16 位的随机字符串作为 token
2. **内网使用**：建议只在局域网内使用，不要暴露到公网
3. **禁用验证需谨慎**：仅在可信的内网环境中才将 token 设置为空
4. **定期更换 token**：定期更换 token 提高安全性
5. **配合防火墙**：如果必须从外网访问，建议配合 VPN 或防火墙规则限制访问来源

## License

MIT
