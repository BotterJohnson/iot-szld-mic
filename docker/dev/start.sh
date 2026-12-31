#!/bin/sh
# 每次启动都从挂载的源码重新构建。任一步失败即退出，不运行上次的二进制。
set -eu

# build_service 只编译六个约定入口，产物放在容器可写层。
build_service() {
    case "$1" in
        api)
            package=./api
            config=api/etc/gateway-api.yaml
            ;;
        identity|device|rhythm|platform|integration)
            package="./rpc/$1"
            config="rpc/$1/etc/$1.yaml"
            ;;
        *)
            echo "未知后端服务" >&2
            exit 2
            ;;
    esac
    test -r "$config"
    echo "正在构建 $1"
    go build -mod=readonly -p=1 -o "/app/bin/$1" "$package"
}

mkdir -p /app/bin
# 冷启动共用本地构建卷的文件锁，防止六个编译器同时争用内存，退出时自动释放。
exec 9>"$GOCACHE/.dev-build.lock"
flock -x 9
if [ "$1" = build-all ]; then
    for service in identity device rhythm platform integration api; do
        build_service "$service"
    done
    echo "六个后端入口编译完成"
    exit 0
fi

build_service "$1"
exec 9>&-
exec "/app/bin/$1" -f "$config"
