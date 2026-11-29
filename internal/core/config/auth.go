package config

import (
	"fmt"
	"time"
)

type Auth struct {
	Admin Session `yaml:"admin"`
}

type Session struct {
	TokenTTL              time.Duration `yaml:"token_ttl"`
	AllowMultipleSessions bool          `yaml:"allow_multiple_sessions"`
	LoginLimit            int           `yaml:"login_limit"`
	LoginWindow           time.Duration `yaml:"login_window"`
}

func defaultAuth() Auth {
	return Auth{
		Admin: Session{TokenTTL: 24 * time.Hour, AllowMultipleSessions: true, LoginLimit: 10, LoginWindow: time.Minute},
	}
}

func (a Auth) Validate() error {
	admin := a.Admin
	if admin.TokenTTL < time.Second || admin.LoginLimit < 1 || admin.LoginWindow < time.Second {
		return fmt.Errorf("auth 配置无效")
	}
	return nil
}
