package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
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
	consulClient *api.Client
	sessionID    string
	cron         *cron.Cron
	serviceName  string
	jobs         []CronJob
}

func NewCronManager(consulAddr, serviceName string) (*CronManager, error) {
	config := api.DefaultConfig()
	config.Address = consulAddr

	client, err := api.NewClient(config)
	if err != nil {
		return nil, err
	}

	cm := &CronManager{
		consulClient: client,
		serviceName:  serviceName,
		cron:         cron.New(),
		jobs:         make([]CronJob, 0),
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
			cm.executeWithLock(jobCopy)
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
func cronStatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// 简单的 JSON 响应
	response := fmt.Sprintf(`{"status":"running","jobs":%d,"time":"%s"}`,
		len(globalCronManager.jobs), time.Now().Format(time.RFC3339))
	w.Write([]byte(response))
}

// 定时任务列表处理器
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

	// 启动 HTTP 服务器
	log.Printf("Starting HTTP server on port %s", appPort)
	log.Fatal(http.ListenAndServe(":"+appPort, nil))
}
