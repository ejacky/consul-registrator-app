# 两台机器 Consul 服务发现和负载均衡系统

这个项目演示了如何使用 Consul、Registrator、Consul Template 和 Nginx 构建一个两台机器部署的服务发现和负载均衡系统。

## 架构组件

### 1. Consul 集群
- **机器1 (Consul Server)**: 运行 Consul Server，负责服务注册和发现
- **机器2 (Consul Client)**: 运行 Consul Client，连接到 Server
- 单数据中心架构，无需选举

### 2. Registrator
- 自动注册 Docker 容器到 Consul
- 每台机器一个 Registrator 实例
- 监听 Docker 事件，自动注册/注销服务

### 3. Consul Template
- 监听 Consul 服务变化
- 动态生成 Nginx 配置文件
- 支持服务健康检查和故障转移

### 4. Nginx 负载均衡器
- 基于 Consul Template 生成的配置
- 支持跨机器负载均衡
- 智能故障转移和健康检查

## 端口配置说明

### 服务端口分配
- **机器1**: `app-server-1` (8081), `app-server-2` (8082)
- **机器2**: `app-client-1` (8081), `app-client-2` (8082), `app-client-only` (8083)

### 跨机器访问原理
- 容器内都使用80端口，映射到不同的主机端口
- 通过主机IP和映射端口实现跨机器访问
- Consul 注册的是 `主机IP:主机端口` 格式

## 快速开始

### 1. 配置网络
首先修改 `env.server` 和 `env.client` 文件中的 IP 地址：
```bash
# env.server (机器1)
CONSUL_SERVER_IP=192.168.1.100
CONSUL_CLIENT_IP=192.168.1.101

# env.client (机器2)
CONSUL_SERVER_IP=192.168.1.100
CONSUL_CLIENT_IP=192.168.1.101
```

### 2. 启动系统

#### 机器1 (Consul Server)
```bash
# 给脚本执行权限
chmod +x start-server.sh stop-server.sh

# 启动机器1服务
./start-server.sh
```

#### 机器2 (Consul Client)
```bash
# 给脚本执行权限
chmod +x start-client.sh stop-client.sh

# 启动机器2服务
./start-client.sh
```

### 3. 访问服务
- **Consul Server UI**: http://机器1IP:8500
- **Consul Client UI**: http://机器2IP:8500
- **Nginx 负载均衡**: http://机器1IP:80
- **健康检查**: http://机器1IP:80/health
- **Consul 状态页面**: http://机器1IP:80/consul-status

### 4. 测试系统
```bash
# 在机器1上运行测试脚本
chmod +x test-cluster.sh
./test-cluster.sh

# 测试多定时任务功能
chmod +x test-multi-cron.sh
./test-multi-cron.sh
```

## 服务配置

### 示例应用服务
系统包含多个示例应用服务：

#### 机器1 (Server) 服务：
- `app-server-1`, `app-server-2`: 机器1中的应用实例

#### 机器2 (Client) 服务：
- `app-client-1`, `app-client-2`: 机器2中的应用实例
- `app-client-only`: 只在机器2运行的独有服务

每个服务都通过环境变量配置：
```yaml
environment:
  - SERVICE_NAME=webapp
  - SERVICE_TAGS=server,web  # 或 client,web
  - SERVICE_PORT=80
```

## 负载均衡策略

### 1. 智能负载均衡
- 自动发现所有机器上的服务
- 支持权重配置（Server 权重 2，Client 权重 1）
- 自动故障转移

### 2. 机器特定路由
- `/server/`: 强制使用机器1服务
- `/client/`: 强制使用机器2服务
- `/client-only/`: 访问机器2独有服务
- `/`: 智能负载均衡

### 3. 健康检查
- 自动检测服务健康状态
- 不健康的服务自动从负载均衡池中移除
- 支持故障恢复后自动重新加入

### 4. 多定时任务处理
- 在 Golang 应用内部实现多个定时任务
- 每个任务使用独立的分布式锁
- 支持不同频率的定时任务（每小时、每天、每30分钟等）
- 使用 Consul Leader Election 避免重复执行
- 自动故障转移

## 监控和调试

### 1. 查看服务注册状态
```bash
# 查看所有服务
curl http://机器1IP:8500/v1/catalog/services

# 查看特定服务健康状态
curl http://机器1IP:8500/v1/health/service/webapp

# 查看机器特定服务
curl "http://机器1IP:8500/v1/health/service/webapp?tag=server"
curl "http://机器1IP:8500/v1/health/service/webapp?tag=client"
```

### 2. 查看 Nginx 配置
```bash
# 进入 Nginx 容器查看生成的配置
docker exec -it nginx-lb cat /etc/nginx/conf.d/default.conf
```

### 3. 查看日志
```bash
# 机器1 - 查看所有服务日志
docker-compose --env-file env.server logs -f

# 机器2 - 查看所有服务日志
docker-compose -f docker-compose-client.yml --env-file env.client logs -f

# 查看特定服务日志
docker-compose --env-file env.server logs -f nginx
docker-compose --env-file env.server logs -f consul-server

# 查看应用日志（包含定时任务）
docker logs app-server-1
docker logs app-client-1

# 查看特定定时任务执行情况
docker logs app-server-1 | grep "database_cleanup"
docker logs app-server-1 | grep "log_rotation"
docker logs app-server-1 | grep "data_sync"

# 查看定时任务状态
curl http://localhost:8081/cron/status
curl http://localhost:8081/cron/jobs
```

## 多定时任务管理

### 定时任务列表
- **数据库清理**: 每小时执行 (`@every 1h`)
- **日志轮转**: 每天执行 (`@daily`)
- **数据同步**: 每30分钟执行 (`@every 30m`)
- **健康检查**: 每5分钟执行 (`@every 5m`)
- **报告生成**: 每天午夜执行 (`0 0 * * *`)

### 添加新定时任务
在 `golang-app-example/main.go` 中添加新任务：

```go
{
    Name:        "new_task",
    Schedule:    "@every 2h",
    Handler:     cm.newTask,
    LockKey:     "cron/new_task",
    Description: "新任务描述",
}
```

### 监控接口
```bash
# 查看任务状态
curl http://localhost:8081/cron/status

# 查看任务列表
curl http://localhost:8081/cron/jobs

# 查看锁状态
curl http://localhost:8500/v1/kv/cron/database_cleanup
curl http://localhost:8500/v1/kv/cron/log_rotation
```

### 工作原理
- 每个任务使用独立的分布式锁
- 只有获得锁的机器执行任务
- 自动故障转移和锁超时处理
- 支持不同频率的任务调度

## 扩展和自定义

### 1. 添加新服务
在 `docker-compose.yml` 或 `docker-compose-client.yml` 中添加新服务，设置正确的环境变量。

### 2. 修改负载均衡策略
编辑 `templates/nginx.conf.ctmpl` 文件，调整权重和策略。

### 3. 添加更多机器
创建新的 docker-compose 文件，配置 Consul Client 连接到 Server。

## 故障排除

### 1. 服务无法注册
- 检查 Registrator 是否正常运行
- 确认 Docker socket 挂载正确
- 查看 Registrator 日志

### 2. 负载均衡不工作
- 检查 Consul Template 是否正常运行
- 查看生成的 Nginx 配置
- 确认服务健康状态

### 3. 跨机器访问问题
- 检查端口映射配置
- 确认防火墙设置
- 验证服务注册地址

### 4. 端口冲突
- 确保每台机器的主机端口不重复
- 检查端口占用情况
- 使用不同端口范围

## 停止系统

### 停止机器1
```bash
# 停止机器1服务
./stop-server.sh

# 或者使用 docker-compose
docker-compose --env-file env.server down
```

### 停止机器2
```bash
# 停止机器2服务
./stop-client.sh

# 或者使用 docker-compose
docker-compose -f docker-compose-client.yml --env-file env.client down
```

## 清理数据
```bash
# 机器1 - 停止并清理所有数据
docker-compose --env-file env.server down -v
docker volume prune -f

# 机器2 - 停止并清理所有数据
docker-compose -f docker-compose-client.yml --env-file env.client down -v
docker volume prune -f
```
