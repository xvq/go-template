package config

import (
	"fmt"
	"time"
)

type Schedule struct {
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

func defaultSchedule() Schedule {
	return Schedule{
		ShutdownTimeout: 15 * time.Second,
	}
}

func (s Schedule) Validate() error {
	if s.ShutdownTimeout <= 0 {
		return fmt.Errorf("schedule.shutdown_timeout 必须大于零")
	}
	return nil
}
