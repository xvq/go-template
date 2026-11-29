package config

import (
	"fmt"
	"time"
)

type Server struct {
	StatusEnabled   bool          `yaml:"status_enabled"`
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	IdleTimeout     time.Duration `yaml:"idle_timeout"`
	RequestTimeout  time.Duration `yaml:"request_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
	BodyLimit       int           `yaml:"body_limit"`
	CORSOrigins     []string      `yaml:"cors_origins"`
	TrustedProxies  []string      `yaml:"trusted_proxies"`
}

func defaultServer() Server {
	return Server{
		Host:            "127.0.0.1",
		Port:            8080,
		ReadTimeout:     15 * time.Second,
		WriteTimeout:    60 * time.Second,
		IdleTimeout:     60 * time.Second,
		RequestTimeout:  30 * time.Second,
		ShutdownTimeout: 15 * time.Second,
		BodyLimit:       4 << 20,
	}
}

func (s Server) Validate() error {
	if s.Port < 1 || s.Port > 65535 || s.BodyLimit < 1 ||
		s.ReadTimeout <= 0 || s.WriteTimeout <= 0 || s.IdleTimeout <= 0 ||
		s.RequestTimeout <= 0 || s.ShutdownTimeout <= 0 {
		return fmt.Errorf("server 配置无效")
	}
	return nil
}
