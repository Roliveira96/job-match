package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	NATS     NATSConfig
	MinIO    MinIOConfig
	Keycloak KeycloakConfig
	Mail     MailConfig
}

type ServerConfig struct {
	Port     string
	Env      string
	LogLevel string
}

type DatabaseConfig struct {
	DSN string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type NATSConfig struct {
	URL string
}

type MinIOConfig struct {
	Endpoint      string
	AccessKey     string
	SecretKey     string
	UseSSL        bool
	BucketAvatars string
}

type KeycloakConfig struct {
	BaseURL       string
	Realm         string
	ClientID      string
	ClientSecret  string
	AdminUser     string
	AdminPassword string
}

type MailConfig struct {
	Host string
	Port int
	From string
}

func Load() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()
	_ = viper.ReadInConfig()

	if viper.GetString("DATABASE_URL") == "" {
		return nil, fmt.Errorf("DATABASE_URL não definido: .env não encontrado no diretório atual — rode a partir de backend/ (make dev-backend) ou exporte as variáveis")
	}

	return &Config{
		Server: ServerConfig{
			Port:     viper.GetString("PORT"),
			Env:      viper.GetString("ENV"),
			LogLevel: viper.GetString("LOG_LEVEL"),
		},
		Database: DatabaseConfig{
			DSN: viper.GetString("DATABASE_URL"),
		},
		Redis: RedisConfig{
			Addr:     viper.GetString("REDIS_ADDR"),
			Password: viper.GetString("REDIS_PASSWORD"),
			DB:       viper.GetInt("REDIS_DB"),
		},
		NATS: NATSConfig{
			URL: viper.GetString("NATS_URL"),
		},
		MinIO: MinIOConfig{
			Endpoint:      viper.GetString("MINIO_ENDPOINT"),
			AccessKey:     viper.GetString("MINIO_ACCESS_KEY"),
			SecretKey:     viper.GetString("MINIO_SECRET_KEY"),
			UseSSL:        viper.GetBool("MINIO_USE_SSL"),
			BucketAvatars: viper.GetString("MINIO_BUCKET_AVATARS"),
		},
		Keycloak: KeycloakConfig{
			BaseURL:       viper.GetString("KEYCLOAK_BASE_URL"),
			Realm:         viper.GetString("KEYCLOAK_REALM"),
			ClientID:      viper.GetString("KEYCLOAK_CLIENT_ID"),
			ClientSecret:  viper.GetString("KEYCLOAK_CLIENT_SECRET"),
			AdminUser:     viper.GetString("KEYCLOAK_ADMIN_USER"),
			AdminPassword: viper.GetString("KEYCLOAK_ADMIN_PASSWORD"),
		},
		Mail: MailConfig{
			Host: viper.GetString("MAIL_HOST"),
			Port: viper.GetInt("MAIL_PORT"),
			From: viper.GetString("MAIL_FROM"),
		},
	}, nil
}
