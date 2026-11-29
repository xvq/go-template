package config

import (
	"fmt"
	"strings"
	"time"
)

type QueueRedis struct {
	Address  string `yaml:"address"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type Queue struct {
	Enabled         bool           `yaml:"enabled"`
	Concurrency     int            `yaml:"concurrency"`
	DefaultQueue    string         `yaml:"default_queue"`
	MaxRetry        int            `yaml:"max_retry"`
	TaskTimeout     time.Duration  `yaml:"task_timeout"`
	ShutdownTimeout time.Duration  `yaml:"shutdown_timeout"`
	Queues          map[string]int `yaml:"queues"`
	Redis           QueueRedis     `yaml:"redis"`
}

func defaultQueue() Queue {
	return Queue{
		Concurrency:     10,
		DefaultQueue:    "default",
		MaxRetry:        3,
		TaskTimeout:     5 * time.Minute,
		ShutdownTimeout: 15 * time.Second,
		Queues:          map[string]int{"default": 1},
	}
}

func (q Queue) Validate() error {
	if !q.Enabled {
		return fmt.Errorf("队列未启用，请设置 queue.enabled: true")
	}
	if q.Concurrency < 1 || q.MaxRetry < 0 || q.TaskTimeout <= 0 || q.ShutdownTimeout <= 0 ||
		q.DefaultQueue == "" || q.Queues[q.DefaultQueue] <= 0 || q.Redis.DB < 0 {
		return fmt.Errorf("queue 配置无效")
	}
	for name, weight := range q.Queues {
		if strings.TrimSpace(name) == "" || weight < 1 {
			return fmt.Errorf("queue.queues 无效")
		}
	}
	return nil
}

// The queue uses the shared Redis timeout even when it has a dedicated address.
func (q Queue) validateRedis(redis Redis) error {
	if q.Redis.Address == "" && redis.Address == "" {
		return fmt.Errorf("队列 Redis 地址不能为空")
	}
	if redis.Timeout <= 0 || (q.Redis.Address == "" && redis.DB < 0) {
		return fmt.Errorf("队列 Redis 超时或数据库编号无效")
	}
	return nil
}
