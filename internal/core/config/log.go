package config

import (
	"fmt"
	"log/slog"
	"strings"
)

type Log struct {
	Level      string `yaml:"level"`
	Output     string `yaml:"output"`
	Dir        string `yaml:"dir"`
	MaxSizeMB  int    `yaml:"max_size_mb"`
	MaxBackups int    `yaml:"max_backups"`
	MaxAgeDays int    `yaml:"max_age_days"`
	Compress   bool   `yaml:"compress"`
}

func defaultLog() Log {
	return Log{
		Level:      "info",
		Output:     "stdout",
		Dir:        "logs",
		MaxSizeMB:  100,
		MaxBackups: 7,
		MaxAgeDays: 14,
		Compress:   true,
	}
}

func (l Log) Validate() error {
	var level slog.Level
	if err := level.UnmarshalText([]byte(l.Level)); err != nil {
		return fmt.Errorf("log.level 无效")
	}
	if l.Output != "stdout" && l.Output != "file" && l.Output != "both" {
		return fmt.Errorf("log.output 必须为 stdout/file/both")
	}
	if l.MaxSizeMB <= 0 || l.MaxBackups < 0 || l.MaxAgeDays < 0 || strings.TrimSpace(l.Dir) == "" {
		return fmt.Errorf("日志配置无效")
	}
	return nil
}
