#!/bin/bash

# 测试多定时任务功能

echo "=== 测试多定时任务功能 ==="

# 等待服务启动
echo "等待服务启动..."
sleep 10

# 测试应用健康状态
echo "1. 测试应用健康状态..."
echo "应用健康检查:"
curl -s http://localhost:8081/health
echo ""
curl -s http://localhost:8082/health
echo ""

# 测试定时任务状态
echo "2. 测试定时任务状态..."
echo "定时任务状态:"
curl -s http://localhost:8081/cron/status | jq .
echo ""
curl -s http://localhost:8082/cron/status | jq .
echo ""

# 测试定时任务列表
echo "3. 测试定时任务列表..."
echo "定时任务列表:"
curl -s http://localhost:8081/cron/jobs | jq .
echo ""

# 测试多个锁
echo "4. 测试多个定时任务锁..."
echo "检查各个定时任务的锁状态:"

# 数据库清理锁
echo "数据库清理锁:"
curl -s http://localhost:8500/v1/kv/cron/database_cleanup | jq .

# 日志轮转锁
echo "日志轮转锁:"
curl -s http://localhost:8500/v1/kv/cron/log_rotation | jq .

# 数据同步锁
echo "数据同步锁:"
curl -s http://localhost:8500/v1/kv/cron/data_sync | jq .

# 健康检查锁
echo "健康检查锁:"
curl -s http://localhost:8500/v1/kv/cron/health_check | jq .

# 报告生成锁
echo "报告生成锁:"
curl -s http://localhost:8500/v1/kv/cron/report_generation | jq .

echo ""

# 监控定时任务执行
echo "5. 监控定时任务执行..."
echo "观察60秒内的定时任务执行情况..."
for i in {1..6}; do
    echo "第 $i 次检查 ($(date)):"
    echo "机器1应用日志:"
    docker logs app-server-1 2>/dev/null | tail -3 | grep -E "(Lock acquired|Job.*completed|Lock not acquired)" || echo "无相关日志"
    echo "机器2应用日志:"
    docker logs app-client-1 2>/dev/null | tail -3 | grep -E "(Lock acquired|Job.*completed|Lock not acquired)" || echo "无相关日志"
    echo "---"
    sleep 10
done

echo ""

# 测试锁竞争
echo "6. 测试锁竞争..."
echo "同时创建多个锁，测试竞争机制..."

# 创建多个不同任务的锁请求
for task in database_cleanup log_rotation data_sync health_check report_generation; do
    (
        LOCK_ID=$(curl -s -X PUT http://localhost:8500/v1/session/create -d "{\"Name\":\"test-$task-lock\",\"TTL\":\"10s\"}" | jq -r '.ID')
        if [ "$LOCK_ID" != "null" ]; then
            echo "锁 $task 获取成功: $LOCK_ID"
            sleep 1
            curl -s -X PUT http://localhost:8500/v1/session/destroy/$LOCK_ID
            echo "锁 $task 已释放"
        else
            echo "锁 $task 获取失败"
        fi
    ) &
done

wait
echo "锁竞争测试完成"

echo ""

# 显示定时任务统计
echo "7. 定时任务统计..."
echo "查看各个定时任务的执行统计:"

# 统计各任务的执行次数
for task in database_cleanup log_rotation data_sync health_check report_generation; do
    count=$(docker logs app-server-1 2>/dev/null | grep -c "Job $task completed" || echo "0")
    echo "任务 $task 在机器1执行次数: $count"
done

for task in database_cleanup log_rotation data_sync health_check report_generation; do
    count=$(docker logs app-client-1 2>/dev/null | grep -c "Job $task completed" || echo "0")
    echo "任务 $task 在机器2执行次数: $count"
done

echo ""
echo "多定时任务测试完成！"
