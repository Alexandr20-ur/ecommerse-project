package config

import (
	"ecommerce/internal/helpers"
	"ecommerce/pkg/log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DB    DBConfig
	Redis RedisConfig
	JWT   JWTConfig
	VK    VKConfig
}

type DBConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type JWTConfig struct {
	Secret          string
	AccessTTL       time.Duration
	RefreshTTL      time.Duration
	RefreshRotation bool // выдавать новый refresh при каждом refresh
	Leeway          time.Duration
}

type VKConfig struct {
	VKApiEndpoint string
	VKApiVersion  string
	AccessToken   string
	VKApiToken    string
}

func (config *Config) LoadConfig(logger *log.Logger) error {
	err := godotenv.Load()
	if err != nil {
		logger.Error("Failder reading env file: " + err.Error())
		return err
	}

	config.DB = DBConfig{
		URL:             os.Getenv("DATABASE_DSN"),
		MaxConns:        10, // или по формуле ниже
		MinConns:        2,
		MaxConnIdleTime: 5 * time.Minute,
		MaxConnLifetime: 30 * time.Minute,
	}

	config.JWT = JWTConfig{
		Secret:          os.Getenv("JWT_SECRET"),
		AccessTTL:       helpers.ParseDuration("JWT_ACCESS_TTL", 1*time.Hour),
		RefreshTTL:      helpers.ParseDuration("JWT_REFRESH_TTL", 1*time.Hour),
		Leeway:          30 * time.Second,
		RefreshRotation: true,
	}

	config.VK = VKConfig{
		VKApiEndpoint: os.Getenv("VK_API_ENDPOINT"),
		VKApiVersion:  os.Getenv("VK_API_VERSION"),
		AccessToken:   os.Getenv("VK_ACCESS_TOKEN"),
		VKApiToken:    os.Getenv("VK_API_TOKEN"),
	}
	return nil
}

func NewConfig(logger *log.Logger) (*Config, error) {
	cfg := &Config{}
	if err := cfg.LoadConfig(logger); err != nil {
		return nil, err
	}

	return cfg, nil
}
