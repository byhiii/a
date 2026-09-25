package config

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config 全局配置
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	RabbitMQ RabbitMQConfig `yaml:"rabbitmq"`
	JWT      JWTConfig      `yaml:"jwt"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	Charset  string `yaml:"charset"`
}

type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type RabbitMQConfig struct {
	URL string `yaml:"url"`
}

type JWTConfig struct {
	Secret      string `yaml:"secret"`
	ExpireHours int    `yaml:"expire_hours"`
}

// DSN 生成 MySQL 连接字符串
func (d *DatabaseConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=true&loc=Local",
		d.User, d.Password, d.Host, d.Port, d.DBName, d.Charset)
}

// Load 从 YAML 文件加载配置
// 环境变量优先级高于 YAML（如 DB_PASSWORD 覆盖 database.password）
func Load(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	return parseConfig(data)
}

// AutoLoad 自动查找配置文件（多路径尝试）
// 优先使用环境变量 CONFIG_PATH，其次尝试常见路径
func AutoLoad() (*Config, error) {
	// 1. 环境变量
	if p := os.Getenv("CONFIG_PATH"); p != "" {
		return Load(p)
	}

	// 2. 常见路径（从 cmd/ 子目录运行时需要 ../）
	paths := []string{
		"config/config.yaml",
		"../config/config.yaml",
		"../../config/config.yaml",
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return Load(p)
		}
	}

	return nil, fmt.Errorf("找不到 config.yaml，请设置环境变量 CONFIG_PATH")
}

func parseConfig(data []byte) (*Config, error) {
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	applyEnvOverrides(cfg)
	return cfg, nil
}

// applyEnvOverrides 用环境变量覆盖配置。
//
// 容器编排场景下必须能覆盖全部下游地址：配置文件里写的是 127.0.0.1，
// 而容器内 MySQL/Redis/RabbitMQ 分别是独立的服务名，靠挂载第二份配置文件
// 容易出错（此前 docker-compose 的 CONFIG_PATH 与 Dockerfile 的拷贝路径
// 就不一致）。这里把地址类字段全部开放给环境变量。
func applyEnvOverrides(cfg *Config) {
	// 服务
	envInt("SERVER_PORT", &cfg.Server.Port)
	envStr("SERVER_MODE", &cfg.Server.Mode)

	// MySQL
	envStr("DB_HOST", &cfg.Database.Host)
	envInt("DB_PORT", &cfg.Database.Port)
	envStr("DB_USER", &cfg.Database.User)
	envStr("DB_PASSWORD", &cfg.Database.Password)
	envStr("DB_NAME", &cfg.Database.DBName)
	envStr("DB_CHARSET", &cfg.Database.Charset)

	// Redis
	envStr("REDIS_ADDR", &cfg.Redis.Addr)
	envStr("REDIS_PASSWORD", &cfg.Redis.Password)
	envInt("REDIS_DB", &cfg.Redis.DB)

	// RabbitMQ
	envStr("RABBITMQ_URL", &cfg.RabbitMQ.URL)

	// JWT
	envStr("JWT_SECRET", &cfg.JWT.Secret)
	envInt("JWT_EXPIRE_HOURS", &cfg.JWT.ExpireHours)
}

func envStr(key string, dst *string) {
	if v := os.Getenv(key); v != "" {
		*dst = v
	}
}

func envInt(key string, dst *int) {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			*dst = n
		}
	}
}

// Validate 校验必填项，尽早失败而不是连接到一半才报出难定位的错误
func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("server.port 非法: %d", c.Server.Port)
	}
	if c.Database.Host == "" || c.Database.DBName == "" {
		return fmt.Errorf("database.host 与 database.dbname 不能为空")
	}
	if c.Database.Charset == "" {
		c.Database.Charset = "utf8mb4"
	}
	if c.Redis.Addr == "" {
		return fmt.Errorf("redis.addr 不能为空")
	}
	if c.RabbitMQ.URL == "" {
		return fmt.Errorf("rabbitmq.url 不能为空")
	}
	if c.JWT.Secret == "" {
		return fmt.Errorf("jwt.secret 不能为空")
	}
	if c.JWT.ExpireHours <= 0 {
		c.JWT.ExpireHours = 24
	}
	return nil
}
