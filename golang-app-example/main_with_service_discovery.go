package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/hashicorp/consul/api"
	"github.com/robfig/cron/v3"
)

type CronJob struct {
	Name        string
	Schedule    string
	Handler     func()
	LockKey     string
	Description string
}

type CronManager struct {
	consulClient     *api.Client
	sessionID        string
	cron             *cron.Cron
	serviceName      string
	jobs             []CronJob
	serviceDiscovery *ServiceDiscovery
}

func NewCronManager(consulAddr, serviceName string) (*CronManager, error) {
	config := api.DefaultConfig()
	config.Address = consulAddr

	client, err := api.NewClient(config)
	if err != nil {
		return nil, err
	}

	// 创建服务发现客户端
	serviceDiscovery, err := NewServiceDiscovery(consulAddr)
	if err != nil {
		return nil, err
	}

	cm := &CronManager{
		consulClient:     client,
		serviceName:      serviceName,
		cron:             cron.New(),
		jobs:             make([]CronJob, 0),
		serviceDiscovery: serviceDiscovery,
	}

	// 初始化默认的定时任务
	cm.initializeJobs()

	return cm, nil
}

// 初始化多个定时任务
func (cm *CronManager) initializeJobs() {
	cm.jobs = []CronJob{
		{
			Name:        "database_cleanup",
			Schedule:    "@every 1h", // 每小时执行一次
			Handler:     cm.databaseCleanup,
			LockKey:     "cron/database_cleanup",
			Description: "数据库清理任务",
		},
		{
			Name:        "log_rotation",
			Schedule:    "@daily", // 每天执行一次
			Handler:     cm.logRotation,
			LockKey:     "cron/log_rotation",
			Description: "日志轮转任务",
		},
		{
			Name:        "data_sync",
			Schedule:    "@every 30m", // 每30分钟执行一次
			Handler:     cm.dataSync,
			LockKey:     "cron/data_sync",
			Description: "数据同步任务",
		},
		{
			Name:        "health_check",
			Schedule:    "@every 5m", // 每5分钟执行一次
			Handler:     cm.healthCheck,
			LockKey:     "cron/health_check",
			Description: "健康检查任务",
		},
		{
			Name:        "report_generation",
			Schedule:    "0 0 * * *", // 每天午夜执行
			Handler:     cm.reportGeneration,
			LockKey:     "cron/report_generation",
			Description: "报告生成任务",
		},
		{
			Name:        "cross_machine_sync",
			Schedule:    "@every 10m", // 每10分钟执行一次
			Handler:     cm.crossMachineSync,
			LockKey:     "cron/cross_machine_sync",
			Description: "跨机器同步任务",
		},
	}
}

func (cm *CronManager) Start() error {
	// 创建 Consul session
	session := &api.SessionEntry{
		Name:     "golang-cron-lock",
		TTL:      "30s",
		Behavior: "release",
	}

	sessionID, _, err := cm.consulClient.Session().Create(session, nil)
	if err != nil {
		return err
	}

	cm.sessionID = sessionID

	// 为每个定时任务添加调度
	for _, job := range cm.jobs {
		jobCopy := job // 创建副本避免闭包问题
		cm.cron.AddFunc(job.Schedule, func() {
			//cm.executeWithLock(jobCopy)
			ok, _ := cm.shouldRunNow(fmt.Sprintf("cron/%s/last_run", jobCopy.Name), 30*time.Second)
			if !ok {
				return // 本次全局已跑过，跳过
			}
			jobCopy.Handler()
		})
		log.Printf("Added cron job: %s (%s) - %s", job.Name, job.Schedule, job.Description)
	}

	// 启动 cron
	cm.cron.Start()

	return nil
}

func (cm *CronManager) executeWithLock(job CronJob) {
	// 尝试获取锁
	kv := &api.KVPair{
		Key:     job.LockKey,
		Value:   []byte("locked"),
		Session: cm.sessionID,
	}

	acquired, _, err := cm.consulClient.KV().Acquire(kv, nil)
	if err != nil {
		log.Printf("Error acquiring lock for job %s: %v", job.Name, err)
		return
	}

	if acquired {
		log.Printf("Lock acquired for job %s, executing...", job.Name)

		// 执行定时任务
		startTime := time.Now()
		job.Handler()
		duration := time.Since(startTime)

		// 释放锁
		cm.consulClient.KV().Release(kv, nil)
		log.Printf("Job %s completed in %v, lock released", job.Name, duration)
	} else {
		log.Printf("Lock not acquired for job %s, skipping...", job.Name)
	}
}

// 例如: lastRunKey = fmt.Sprintf("%s/%s/last_run", cm.serviceName, job.Name)
func (cm *CronManager) shouldRunNow(lastRunKey string, minInterval time.Duration) (bool, *api.KVPair) {
	kv := cm.consulClient.KV()
	pair, _, err := kv.Get(lastRunKey, nil)
	if err != nil {
		log.Printf("get last_run error: %v", err)
		return false, nil
	}
	nowUnix := time.Now().Unix()

	// 不存在则尝试创建
	if pair == nil {
		pair = &api.KVPair{Key: lastRunKey, Value: []byte(fmt.Sprintf("%d", nowUnix))}
		pair.ModifyIndex = 0 // 新建 CAS
		ok, _, err := kv.CAS(pair, nil)
		if err != nil {
			log.Printf("CAS create last_run error: %v", err)
			return false, nil
		}
		return ok, pair
	}

	// 已存在则检查间隔
	last, _ := strconv.ParseInt(string(pair.Value), 10, 64)
	if time.Since(time.Unix(last, 0)) < minInterval {
		return false, pair
	}

	// 尝试用 CAS 更新为当前时间（只有一个实例能成功）
	newPair := &api.KVPair{
		Key:         pair.Key,
		Value:       []byte(fmt.Sprintf("%d", nowUnix)),
		ModifyIndex: pair.ModifyIndex,
	}
	ok, _, err := kv.CAS(newPair, nil)
	if err != nil {
		log.Printf("CAS update last_run error: %v", err)
		return false, nil
	}
	return ok, newPair
}

// 数据库清理任务
func (cm *CronManager) databaseCleanup() {
	log.Printf("Executing database cleanup at %v", time.Now())

	// 这里实现数据库清理逻辑
	// 例如：删除过期数据、清理临时表等

	// 模拟任务执行
	time.Sleep(3 * time.Second)
	log.Println("Database cleanup completed")
}

// 日志轮转任务
func (cm *CronManager) logRotation() {
	log.Printf("Executing log rotation at %v", time.Now())

	// 这里实现日志轮转逻辑
	// 例如：压缩旧日志、删除过期日志等

	// 模拟任务执行
	time.Sleep(2 * time.Second)
	log.Println("Log rotation completed")
}

// 数据同步任务
func (cm *CronManager) dataSync() {
	log.Printf("Executing data sync at %v", time.Now())

	// 这里实现数据同步逻辑
	// 例如：同步到其他系统、备份数据等

	// 模拟任务执行
	time.Sleep(5 * time.Second)
	log.Println("Data sync completed")
}

// 健康检查任务
func (cm *CronManager) healthCheck() {
	log.Printf("Executing health check at %v", time.Now())

	// 这里实现健康检查逻辑
	// 例如：检查数据库连接、检查外部服务等

	// 模拟任务执行
	time.Sleep(1 * time.Second)
	log.Println("Health check completed")
}

// 报告生成任务
func (cm *CronManager) reportGeneration() {
	log.Printf("Executing report generation at %v", time.Now())

	// 这里实现报告生成逻辑
	// 例如：生成日报、周报、月报等

	// 模拟任务执行
	time.Sleep(10 * time.Second)
	log.Println("Report generation completed")
}

// 跨机器同步任务 - 展示如何使用服务发现
func (cm *CronManager) crossMachineSync() {

	log.Printf("Executing cross machine sync at %v", time.Now())

	// 示例1：获取所有 webapp 服务实例
	addresses, err := cm.serviceDiscovery.GetServiceAddresses("webapp")
	if err != nil {
		log.Printf("Failed to get webapp service addresses: %v", err)
		return
	}

	log.Printf("Found %d webapp service instances:", len(addresses))
	for i, addr := range addresses {
		log.Printf("  Instance %d: %s", i+1, addr)
	}

	// 示例2：根据标签获取特定服务
	serverAddr, err := cm.serviceDiscovery.GetServiceAddressByTag("webapp", "server")
	if err != nil {
		log.Printf("Failed to get server webapp address: %v", err)
	} else {
		log.Printf("Server webapp address: %s", serverAddr)
	}

	clientAddr, err := cm.serviceDiscovery.GetServiceAddressByTag("webapp", "client")
	if err != nil {
		log.Printf("Failed to get client webapp address: %v", err)
	} else {
		log.Printf("Client webapp address: %s", clientAddr)
	}

	// 示例3：调用其他服务
	// 这里可以实际调用其他服务的 API
	// 例如：http.Get(serverAddr + "/api/data")

	// 模拟任务执行
	time.Sleep(3 * time.Second)
	log.Println("Cross machine sync completed")
}

func (cm *CronManager) Stop() {
	cm.cron.Stop()

	// 销毁 session
	if cm.sessionID != "" {
		cm.consulClient.Session().Destroy(cm.sessionID, nil)
	}
}

// 健康检查处理器
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// 全局变量，用于 HTTP 处理器访问
var globalCronManager *CronManager

// 定时任务状态处理器
// 修复 cronStatusHandler 函数中的 JSON 格式
func cronStatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// 简单的 JSON 响应
	response := fmt.Sprintf(`{"status":"running","jobs":%d,"time":"%s"}`,
		len(globalCronManager.jobs), time.Now().Format(time.RFC3339))
	w.Write([]byte(response))
}

// 定时任务列表处理器
// 修复 cronJobsHandler 函数中的 JSON 格式
func cronJobsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// 返回所有定时任务信息
	jobs := make([]map[string]interface{}, 0)
	for _, job := range globalCronManager.jobs {
		jobs = append(jobs, map[string]interface{}{
			"name":        job.Name,
			"schedule":    job.Schedule,
			"description": job.Description,
			"lock_key":    job.LockKey,
		})
	}

	// 简单的 JSON 响应
	response := fmt.Sprintf(`{"jobs":%d,"list":[`, len(jobs))
	for i, job := range jobs {
		if i > 0 {
			response += ","
		}
		response += fmt.Sprintf(`{"name":"%s","schedule":"%s","description":"%s","lock_key":"%s"}`,
			job["name"], job["schedule"], job["description"], job["lock_key"])
	}
	response += "]}"

	w.Write([]byte(response))
}

// 服务发现测试处理器
// 修复 serviceDiscoveryHandler 函数中的 JSON 格式
func serviceDiscoveryHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// 获取所有服务信息
	services, _, err := globalCronManager.consulClient.Catalog().Services(nil)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get services: %v", err), http.StatusInternalServerError)
		return
	}

	// 构建响应
	response := fmt.Sprintf(`{"services":%d,"list":[`, len(services))
	first := true
	for serviceName := range services {
		if !first {
			response += ","
		}
		first = false
		response += fmt.Sprintf("%s", serviceName)
	}
	response += "]}"

	w.Write([]byte(response))
}

// 获取特定服务地址的处理器
func serviceAddressHandler(w http.ResponseWriter, r *http.Request) {
	serviceName := r.URL.Query().Get("service")
	if serviceName == "" {
		http.Error(w, "Missing service parameter", http.StatusBadRequest)
		return
	}

	address, err := globalCronManager.serviceDiscovery.GetServiceAddress(serviceName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get service address: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := fmt.Sprintf(`{"service":"%s","address":"%s"}`, serviceName, address)
	w.Write([]byte(response))
}

func main() {
	// 从环境变量获取配置
	consulAddr := os.Getenv("CONSUL_ADDR")
	if consulAddr == "" {
		consulAddr = "consul-server:8500"
	}

	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		serviceName = "webapp"
	}

	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = "8080"
	}

	log.Printf("Starting Golang app with Consul: %s, Service: %s, Port: %s",
		consulAddr, serviceName, appPort)

	// 创建定时任务管理器
	cronManager, err := NewCronManager(consulAddr, serviceName)
	if err != nil {
		log.Fatal("Failed to create cron manager:", err)
	}

	// 设置全局变量
	globalCronManager = cronManager

	defer cronManager.Stop()

	// 启动定时任务
	if err := cronManager.Start(); err != nil {
		log.Fatal("Failed to start cron manager:", err)
	}

	// 设置 HTTP 路由
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/cron/status", cronStatusHandler)
	http.HandleFunc("/cron/jobs", cronJobsHandler)
	http.HandleFunc("/services", serviceDiscoveryHandler)
	http.HandleFunc("/service/address", serviceAddressHandler)

	// 启动 HTTP 服务器
	log.Printf("Starting HTTP server on port %s", appPort)
	log.Fatal(http.ListenAndServe(":"+appPort, nil))
}
