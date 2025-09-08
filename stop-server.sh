#!/bin/bash

# 停止机器1 (Consul Server) 服务

echo "停止机器1 (Consul Server) 服务..."

# 加载环境变量
if [ -f "env.server" ]; then
    export $(cat env.server | grep -v '^#' | xargs)
fi

# 停止服务
docker-compose --env-file env.server down

# 清理数据卷（可选）
read -p "是否清理数据卷? (y/N): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "清理数据卷..."
    docker-compose --env-file env.server down -v
    docker volume prune -f
fi

echo "机器1 服务已停止"
