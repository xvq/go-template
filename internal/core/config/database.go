package config

import (
	"fmt"
	"time"
)

type Database struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	Username        string        `yaml:"username"`
	Password        string        `yaml:"password"`
	Database        string        `yaml:"database"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
	ConnectTimeout  time.Duration `yaml:"connect_timeout"`
	IOTimeout       time.Duration `yaml:"io_timeout"`
	SlowQuery       time.Duration `yaml:"slow_query"`
}

func defaultDatabase() Database {
	return Database{
		Host:            "127.0.0.1",
		Port:            3306,
		MaxOpenConns:    30,
		MaxIdleConns:    10,
		ConnMaxLifetime: 30 * time.Minute,
		ConnectTimeout:  5 * time.Second,
		IOTimeout:       30 * time.Second,
		SlowQuery:       500 * time.Millisecond,
	}
}

func (d Database) Validate() error {
	if d.Host == "" || d.Port < 1 || d.Port > 65535 || d.Username == "" || d.Database == "" ||
		d.MaxOpenConns < 1 || d.MaxIdleConns < 0 || d.MaxIdleConns > d.MaxOpenConns ||
		d.ConnectTimeout <= 0 || d.IOTimeout <= 0 || d.ConnMaxLifetime <= 0 || d.SlowQuery <= 0 {
		return fmt.Errorf("database 配置缺失或无效")
	}
	return nil
}
