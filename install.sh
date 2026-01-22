#!/bin/sh
# OpenWrt 自动安装脚本
# 使用方法: sh install.sh [架构] [远程主机]
#
# 前置条件：
# 1. 复制 config.example.json 为 config.json 并修改配置
# 2. 复制 lightwake.example.init 为 lightwake.init 并按需修改（可选）

set -e

ARCH=${1:-amd64}
REMOTE_HOST=${2:-root@192.168.1.1}

echo "LightWake OpenWrt 安装脚本"
echo "========================="
echo "架构: $ARCH"
echo "远程主机: $REMOTE_HOST"
echo ""

# 检查配置文件
echo "检查配置文件..."
if [ ! -f "config.json" ]; then
    echo "错误: 未找到 config.json"
    echo "请先复制并配置:"
    echo "  cp config.example.json config.json"
    echo "  vi config.json"
    exit 1
fi

# 检查 init 脚本，使用用户自定义的或示例的
INIT_SCRIPT="lightwake.init"
if [ ! -f "$INIT_SCRIPT" ]; then
    echo "未找到自定义的 lightwake.init，使用示例文件"
    INIT_SCRIPT="lightwake.example.init"
fi

echo "配置文件: config.json"
echo "Init 脚本: $INIT_SCRIPT"
echo ""

# 本地构建
echo "正在编译..."
case $ARCH in
    amd64)
        make build-amd64
        BINARY="build/lightwake-linux-amd64"
        ;;
    arm64)
        make build-arm64
        BINARY="build/lightwake-linux-arm64"
        ;;
    armv7)
        make build-armv7
        BINARY="build/lightwake-linux-armv7"
        ;;
    armv6)
        make build-armv6
        BINARY="build/lightwake-linux-armv6"
        ;;
    mips)
        make build-mips
        BINARY="build/lightwake-linux-mips"
        ;;
    mipsle)
        make build-mipsle
        BINARY="build/lightwake-linux-mipsle"
        ;;
    *)
        echo "错误: 不支持的架构 $ARCH"
        echo "支持的架构: amd64, arm64, armv7, armv6, mips, mipsle"
        exit 1
        ;;
esac

echo "编译完成: $BINARY"
echo ""

echo "准备远程主机并上传文件..."
# 清理旧文件并创建临时目录，同时测试连接
if ! ssh "$REMOTE_HOST" "rm -rf /tmp/lightwake && mkdir -p /tmp/lightwake"; then
    echo "错误: 无法连接到 $REMOTE_HOST"
    echo "请检查:"
    echo "1. SSH 密钥是否配置"
    echo "2. 主机地址是否正确"
    echo "3. 网络连接是否正常"
    exit 1
fi
scp "$BINARY" "$INIT_SCRIPT" config.json "$REMOTE_HOST:/tmp/lightwake/"

echo ""
echo "在远程主机上安装..."
ssh "$REMOTE_HOST" << 'ENDSSH'
set -e

echo "检查并安装 etherwake..."
if ! command -v etherwake >/dev/null 2>&1; then
    echo "etherwake 未安装，正在安装..."
    opkg update
    opkg install etherwake
else
    echo "etherwake 已安装，跳过"
fi

echo "创建目录..."
mkdir -p /etc/lightwake
mkdir -p /usr/bin

echo "安装程序..."
cp /tmp/lightwake/lightwake-* /usr/bin/lightwake
chmod +x /usr/bin/lightwake

echo "安装 init 脚本..."
cp /tmp/lightwake/lightwake.init /etc/init.d/lightwake
chmod +x /etc/init.d/lightwake

echo "配置文件..."
if [ ! -f /etc/lightwake/config.json ]; then
    cp /tmp/lightwake/config.json /etc/lightwake/config.json
    echo "配置文件已安装: /etc/lightwake/config.json"
else
    echo "配置文件已存在，保留现有配置"
fi

echo "清理临时文件..."
rm -rf /tmp/lightwake

echo ""
echo "安装完成！"
echo ""
echo "下一步:"
echo "1. 检查配置: cat /etc/lightwake/config.json"
echo "2. 启动服务: /etc/init.d/lightwake start"
echo "3. 启用开机自启: /etc/init.d/lightwake enable"
echo "4. 查看状态: /etc/init.d/lightwake status"
ENDSSH

echo ""
echo "安装完成！"
echo ""
echo "测试连接:"
echo "curl \"http://192.168.1.1:8080/health\""
