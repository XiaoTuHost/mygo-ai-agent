package config

import (
	"gopkg.in/ini.v1"
	"sync"
)

type ServerConfig struct {
	Port int    `ini:"port"`
	Mode string `ini:"mode"`
}

type MySQLConfig struct {
	Host     string `ini:"host"`
	Port     int    `ini:"port"`
	User     string `ini:"user"`
	Password string `ini:"password"`
	Database string `ini:"database"`
}

type JWTConfig struct {
	Secret string `ini:"secret"`
	Expire int    `ini:"expire"`
}

type PostgresqlConfig struct {
	Host     string `ini:"host"`
	Port     int    `ini:"port"`
	User     string `ini:"user"`
	Password string `ini:"password"`
	Database string `ini:"database"`
	SSLMode  string `ini:"ssl_mode"`
	TimeZone string `ini:"timezone"`
}

type DeepSeekConfig struct {
	BaseUrl string `ini:"base_url"`
	ApiKey  string `ini:"api_key"`
}

type Config struct {
	Server     ServerConfig     `ini:"server"`
	MySQL      MySQLConfig      `ini:"mysql"`
	JWT        JWTConfig        `ini:"jwt"`
	Postgresql PostgresqlConfig `ini:"postgresql"`
	DeepSeek   DeepSeekConfig   `ini:"deepseek"`
}

var cfgData *Config
var once sync.Once

func Get() *Config {
	once.Do(func() {
		cfgData = new(Config)
		cfg, _ := ini.Load("config/config.ini")
		cfg.MapTo(cfgData)
	})

	return cfgData
}
