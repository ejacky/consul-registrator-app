#!/bin/bash

# 停止机器2 (Consul Client) 服务

echo "停止机器2 (Consul Client) 服务..."

# 加载环境变量
if [ -f "env.client" ]; then
    export $(cat env.client | grep -v '^#' | xargs)
fi

# 停止服务
docker-compose -f docker-compose-client.yml --env-file env.client down

# 清理数据卷（可选）
read -p "是否清理数据卷? (y/N): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "清理数据卷..."
    docker-compose -f docker-compose-client.yml --env-file env.client down -v
    docker volume prune -f
fi

echo "机器2 服务已停止"
