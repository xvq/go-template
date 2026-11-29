package config

import (
	"fmt"
	"time"
)

type Redis struct {
	Address  string        `yaml:"address"`
	Username string        `yaml:"username"`
	Password string        `yaml:"password"`
	DB       int           `yaml:"db"`
	Timeout  time.Duration `yaml:"timeout"`
}

func defaultRedis() Redis {
	return Redis{
		Address: "127.0.0.1:6379",
		Timeout: 3 * time.Second,
	}
}

func (r Redis) Validate() error {
	if r.Address == "" || r.DB < 0 || r.Timeout <= 0 {
		return fmt.Errorf("redis 配置无效")
	}
	return nil
}
