#!/bin/bash

# 启动机器2 (Consul Client) 服务

echo "启动机器2 (Consul Client) 服务..."

# 加载环境变量
if [ -f "env.client" ]; then
    export $(cat env.client | grep -v '^#' | xargs)
    echo "已加载环境配置: $COMPOSE_PROJECT_NAME"
fi

# 创建必要的目录
mkdir -p consul/client

# 启动服务
echo "启动 Docker Compose 服务..."
docker-compose -f docker-compose-client.yml --env-file env.client up -d

# 等待服务启动
echo "等待服务启动..."
sleep 30

# 检查服务状态
echo "检查服务状态..."
docker-compose -f docker-compose-client.yml --env-file env.client ps

# 显示访问信息
echo ""
echo "=== 机器2 服务访问信息 ==="
echo "Consul Client UI: http://localhost:8500"
echo "健康检查: http://localhost:80/health"
echo ""
echo "=== 测试命令 ==="
echo "查看服务注册状态:"
echo "curl http://localhost:8500/v1/catalog/services"
echo ""
echo "测试机器2服务:"
echo "curl http://localhost:80/client/"
echo ""
echo "测试机器2独有服务:"
echo "curl http://localhost:80/client-only/"
