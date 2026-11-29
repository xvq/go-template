package config

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App        App        `yaml:"app"`
	Server     Server     `yaml:"server"`
	Log        Log        `yaml:"log"`
	Database   Database   `yaml:"database"`
	Redis      Redis      `yaml:"redis"`
	Auth       Auth       `yaml:"auth"`
	HTTPClient HTTPClient `yaml:"http_client"`
	Schedule   Schedule   `yaml:"schedule"`
	Queue      Queue      `yaml:"queue"`
}

func Defaults() Config {
	return Config{
		App:        defaultApp(),
		Server:     defaultServer(),
		Log:        defaultLog(),
		Database:   defaultDatabase(),
		Redis:      defaultRedis(),
		Auth:       defaultAuth(),
		HTTPClient: defaultHTTPClient(),
		Schedule:   defaultSchedule(),
		Queue:      defaultQueue(),
	}
}

func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("读取配置 %s: %w", path, err)
	}
	return Parse(b)
}

func Parse(b []byte) (Config, error) {
	c := Defaults()
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err := d.Decode(&c); err != nil {
		return c, fmt.Errorf("解析配置: %w", err)
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return c, fmt.Errorf("配置只能包含一个 YAML 文档")
	}
	return c, nil
}

// Validate checks the shared configuration and the components required by the selected command.
func (c Config) Validate(parts ...string) error {
	if err := c.App.Validate(); err != nil {
		return err
	}
	if err := c.Log.Validate(); err != nil {
		return err
	}
	for _, part := range parts {
		var err error
		switch part {
		case "database":
			err = c.Database.Validate()
		case "redis":
			err = c.Redis.Validate()
		case "server":
			if err := c.Server.Validate(); err != nil {
				return err
			}
			err = c.Auth.Validate()
		case "http_client":
			err = c.HTTPClient.Validate()
		case "schedule":
			err = c.Schedule.Validate()
		case "queue":
			if err := c.Queue.Validate(); err != nil {
				return err
			}
			err = c.Queue.validateRedis(c.Redis)
		default:
			return fmt.Errorf("未知配置组件: %s", part)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
