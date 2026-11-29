package config

import (
	"fmt"
	"net/url"
	"time"
)

type HTTPClient struct {
	Timeout             time.Duration `yaml:"timeout"`
	ConnectTimeout      time.Duration `yaml:"connect_timeout"`
	MaxIdleConns        int           `yaml:"max_idle_conns"`
	MaxIdleConnsPerHost int           `yaml:"max_idle_conns_per_host"`
	IdleConnTimeout     time.Duration `yaml:"idle_conn_timeout"`
	Proxy               string        `yaml:"proxy"`
}

func defaultHTTPClient() HTTPClient {
	return HTTPClient{
		Timeout:             30 * time.Second,
		ConnectTimeout:      5 * time.Second,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	}
}

func (h HTTPClient) Validate() error {
	if h.Timeout <= 0 || h.ConnectTimeout <= 0 || h.IdleConnTimeout <= 0 || h.MaxIdleConns < 1 || h.MaxIdleConnsPerHost < 1 {
		return fmt.Errorf("http_client 配置无效")
	}
	if h.Proxy != "" {
		u, err := url.Parse(h.Proxy)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "socks5") {
			return fmt.Errorf("http_client.proxy 无效")
		}
	}
	return nil
}
