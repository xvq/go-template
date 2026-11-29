package config

import (
	"fmt"
	"time"
)

type App struct {
	Name     string `yaml:"name"`
	Timezone string `yaml:"timezone"`
}

// Location resolves the shared business timezone without changing time.Local.
func (a App) Location() (*time.Location, error) {
	if a.Timezone == "" || a.Timezone == "Local" {
		return nil, fmt.Errorf("app.timezone 必须为明确的 IANA 时区或 UTC")
	}
	loc, err := time.LoadLocation(a.Timezone)
	if err != nil {
		return nil, fmt.Errorf("app.timezone 无效: %w", err)
	}
	return loc, nil
}

func defaultApp() App {
	return App{
		Name:     "go-template",
		Timezone: "Asia/Shanghai",
	}
}

func (a App) Validate() error {
	_, err := a.Location()
	return err
}
