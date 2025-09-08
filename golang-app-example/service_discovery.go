package main

import (
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/consul/api"
)

type ServiceDiscovery struct {
	consulClient *api.Client
}

func NewServiceDiscovery(consulAddr string) (*ServiceDiscovery, error) {
	config := api.DefaultConfig()
	config.Address = consulAddr

	client, err := api.NewClient(config)
	if err != nil {
		return nil, err
	}

	return &ServiceDiscovery{
		consulClient: client,
	}, nil
}

// 获取服务的健康实例地址
func (sd *ServiceDiscovery) GetServiceAddress(serviceName string) (string, error) {
	services, _, err := sd.consulClient.Health().Service(serviceName, "", true, nil)
	if err != nil {
		return "", err
	}

	if len(services) == 0 {
		return "", fmt.Errorf("no healthy instances found for service: %s", serviceName)
	}

	// 返回第一个健康实例的地址
	service := services[0]
	address := service.Service.Address
	port := service.Service.Port

	// 如果地址为空，使用节点地址
	if address == "" {
		address = service.Node.Address
	}

	return fmt.Sprintf("http://%s:%d", address, port), nil
}

// 获取服务的所有健康实例
func (sd *ServiceDiscovery) GetServiceAddresses(serviceName string) ([]string, error) {
	services, _, err := sd.consulClient.Health().Service(serviceName, "", true, nil)
	if err != nil {
		return nil, err
	}

	addresses := make([]string, 0, len(services))
	for _, service := range services {
		address := service.Service.Address
		port := service.Service.Port

		// 如果地址为空，使用节点地址
		if address == "" {
			address = service.Node.Address
		}

		addresses = append(addresses, fmt.Sprintf("http://%s:%d", address, port))
	}

	return addresses, nil
}

// 根据标签获取服务地址
func (sd *ServiceDiscovery) GetServiceAddressByTag(serviceName, tag string) (string, error) {
	services, _, err := sd.consulClient.Health().Service(serviceName, tag, true, nil)
	if err != nil {
		return "", err
	}

	if len(services) == 0 {
		return "", fmt.Errorf("no healthy instances found for service: %s with tag: %s", serviceName, tag)
	}

	// 返回第一个健康实例的地址
	service := services[0]
	address := service.Service.Address
	port := service.Service.Port

	// 如果地址为空，使用节点地址
	if address == "" {
		address = service.Node.Address
	}

	return fmt.Sprintf("http://%s:%d", address, port), nil
}

// 带重试的服务地址获取
func (sd *ServiceDiscovery) GetServiceAddressWithRetry(serviceName string, maxRetries int) (string, error) {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		address, err := sd.GetServiceAddress(serviceName)
		if err == nil {
			return address, nil
		}

		lastErr = err
		log.Printf("Attempt %d failed to get service %s: %v", i+1, serviceName, err)

		if i < maxRetries-1 {
			time.Sleep(time.Duration(i+1) * time.Second) // 递增延迟
		}
	}

	return "", fmt.Errorf("failed to get service %s after %d retries: %v", serviceName, maxRetries, lastErr)
}

// 示例：调用其他服务
func (sd *ServiceDiscovery) CallOtherService(serviceName, endpoint string) (string, error) {
	baseURL, err := sd.GetServiceAddress(serviceName)
	if err != nil {
		return "", err
	}

	// 这里可以使用 HTTP 客户端调用其他服务
	// 例如：http.Get(baseURL + endpoint)

	log.Printf("Calling service %s at %s%s", serviceName, baseURL, endpoint)
	return baseURL + endpoint, nil
}
