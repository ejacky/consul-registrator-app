#!/bin/bash

# 启动机器1 (Consul Server) 服务

echo "启动机器1 (Consul Server) 服务..."

# 加载环境变量
if [ -f "env.server" ]; then
    export $(cat env.server | grep -v '^#' | xargs)
    echo "已加载环境配置: $COMPOSE_PROJECT_NAME"
fi

# 创建必要的目录
mkdir -p consul/server templates nginx

# 启动服务
echo "启动 Docker Compose 服务..."
docker-compose --env-file env.server up -d

# 等待服务启动
echo "等待服务启动..."
sleep 30

# 检查服务状态
echo "检查服务状态..."
docker-compose --env-file env.server ps

# 显示访问信息
echo ""
echo "=== 机器1 服务访问信息 ==="
echo "Consul Server UI: http://localhost:8500"
echo "Nginx 负载均衡: http://localhost:80"
echo "健康检查: http://localhost:80/health"
echo "Consul 状态页面: http://localhost:80/consul-status"
echo ""
echo "=== 测试命令 ==="
echo "查看服务注册状态:"
echo "curl http://localhost:8500/v1/catalog/services"
echo ""
echo "测试负载均衡:"
echo "curl http://localhost:80"
echo ""
echo "查看机器1服务:"
echo "curl http://localhost:80/server/"
