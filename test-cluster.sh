#!/bin/bash

# 测试两台机器集群的服务发现和负载均衡

echo "=== 测试两台机器集群的服务发现和负载均衡 ==="

# 等待服务启动
echo "等待服务启动..."
sleep 10

# 测试 Consul Server 健康状态
echo "1. 测试 Consul Server 健康状态..."
echo "Server 健康状态:"
curl -s http://localhost:8500/v1/status/leader
echo ""

# 查看注册的服务
echo "2. 查看注册的服务..."
echo "Server 服务列表:"
curl -s http://localhost:8500/v1/catalog/services | jq .
echo ""

# 查看 webapp 服务详情
echo "3. 查看 webapp 服务详情..."
echo "所有 webapp 服务:"
curl -s http://localhost:8500/v1/health/service/webapp | jq .
echo ""

# 查看机器特定服务
echo "4. 查看机器特定服务..."
echo "Server 机器服务:"
curl -s "http://localhost:8500/v1/health/service/webapp?tag=server" | jq .
echo ""
echo "Client 机器服务:"
curl -s "http://localhost:8500/v1/health/service/webapp?tag=client" | jq .
echo ""

# 测试负载均衡
echo "5. 测试负载均衡..."
for i in {1..5}; do
    echo "请求 $i:"
    curl -s http://localhost:80/health
    echo ""
done

# 测试机器特定路由
echo "6. 测试机器特定路由..."
echo "Server 路由测试:"
curl -s http://localhost:80/server/health
echo ""
echo "Client 路由测试:"
curl -s http://localhost:80/client/health
echo ""

# 测试独有服务
echo "7. 测试机器2独有服务..."
echo "Client-only 服务测试:"
curl -s http://localhost:80/client-only/health
echo ""

# 测试服务发现
echo "8. 测试服务发现..."
echo "通过 Consul DNS 查询:"
nslookup webapp.service.consul localhost
echo ""

# 显示服务分布
echo "9. 服务分布统计..."
echo "Server 机器服务数量:"
curl -s "http://localhost:8500/v1/health/service/webapp?tag=server" | jq '. | length'
echo "Client 机器服务数量:"
curl -s "http://localhost:8500/v1/health/service/webapp?tag=client" | jq '. | length'
echo "Client-only 服务数量:"
curl -s "http://localhost:8500/v1/health/service/client-only-service" | jq '. | length'

echo ""
echo "测试完成！"
