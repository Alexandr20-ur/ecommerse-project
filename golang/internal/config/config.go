package config

import (
	"ecommerce/internal/helpers"
	"ecommerce/pkg/log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DB      DBConfig
	Redis   RedisConfig
	JWT     JWTConfig
	VK      VKConfig
	S3      S3Config
	Service ServiceConfig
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
	GroupID       int // ID сообщества (без минуса), если бот на community token
}

type S3Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
}

type ServiceConfig struct {
	Name           string
	City           string
	PublicBaseURL  string // публичный URL бота (ngrok/домен) для ссылок на PDF
	DownloadSecret string // HMAC для ссылок на PDF (обычно JWT_SECRET)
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

	var vkGroupID int
	if g := strings.TrimSpace(os.Getenv("VK_GROUP_ID")); g != "" {
		if n, err := strconv.Atoi(g); err == nil {
			vkGroupID = n
		}
	}
	config.VK = VKConfig{
		VKApiEndpoint: os.Getenv("VK_API_ENDPOINT"),
		VKApiVersion:  os.Getenv("VK_API_VERSION"),
		AccessToken:   os.Getenv("VK_ACCESS_TOKEN"),
		VKApiToken:    os.Getenv("VK_API_TOKEN"),
		GroupID:       vkGroupID,
	}

	config.S3 = S3Config{
		Endpoint:  os.Getenv("S3_ENDPOINT"),
		AccessKey: os.Getenv("S3_ACCESS_KEY"),
		SecretKey: os.Getenv("S3_SECRET_KEY"),
		Bucket:    os.Getenv("S3_BUCKET"),
		UseSSL:    os.Getenv("S3_USE_SSL") == "true",
	}

	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		serviceName = "АвтоМастер"
	}
	serviceCity := os.Getenv("SERVICE_CITY")
	if serviceCity == "" {
		serviceCity = "Ижевск"
	}
	config.Service = ServiceConfig{
		Name:           serviceName,
		City:           serviceCity,
		PublicBaseURL:  strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/"),
		DownloadSecret: os.Getenv("JWT_SECRET"),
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
