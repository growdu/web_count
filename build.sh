#!/bin/bash
#!/bin/bash
echo "=== 为 Go 1.19 构建 web_count ==="

# 设置环境
export GO111MODULE=on
export GOFLAGS="-buildvcs=false"
export GOPROXY=https://goproxy.cn,direct

# 备份
if [ -f go.mod ]; then
    cp go.mod go.mod.backup
fi

# 创建 go.mod（如果不存在）
if [ ! -f go.mod ]; then
    cat > go.mod << 'EOF'
module web_count

go 1.19

require (
    github.com/gin-gonic/gin v1.9.0
    github.com/gin-contrib/cors v1.4.0
    github.com/lib/pq v1.10.9
)
EOF
fi

# 降级所有依赖到 Go 1.19 兼容版本
echo "安装/降级依赖..."

# 主框架
go get github.com/gin-gonic/gin@v1.9.0
go get github.com/gin-contrib/cors@v1.4.0
go get github.com/lib/pq@v1.10.9

# 间接依赖
go get github.com/gin-contrib/sse@v0.1.0
go get github.com/go-playground/validator/v10@v10.14.0
go get github.com/goccy/go-json@v0.10.2
go get github.com/json-iterator/go@v1.1.12
go get github.com/mattn/go-isatty@v0.0.19
go get github.com/modern-go/concurrent@v0.0.0-20180306012644-bacd9c7ef1dd
go get github.com/modern-go/reflect2@v1.0.2
go get github.com/pelletier/go-toml/v2@v2.0.0
go get github.com/ugorji/go/codec@v1.1.7

# protobuf 相关（关键！）
go get google.golang.org/protobuf@v1.28.1

# golang.org/x 包
go get golang.org/x/text@v0.9.0
go get golang.org/x/sys@v0.10.0
go get golang.org/x/net@v0.12.0
go get golang.org/x/crypto@v0.11.0

# 清理并重新整理
echo "清理缓存..."
go clean -modcache
rm -rf vendor 2>/dev/null

echo "整理依赖..."
go mod tidy

# 构建
echo "开始构建..."
go build -buildvcs=false -o app

if [ $? -eq 0 ]; then
    echo -e "\n✅ 构建成功！"
    echo "文件信息："
    ls -lh app
    echo -e "\n可以运行: ./app"
else
    echo -e "\n❌ 构建失败"
    exit 1
fi
