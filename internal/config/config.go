package config

import (
	"fmt"
	"path/filepath"
	"reflect"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
)

const (
	minJWTSecretLen      = 32
	defaultJWTSecret     = "secret"
	defaultAppPort       = 8080
	defaultLogLevel      = "info"
	defaultDatabaseDSN   = "host=localhost user=postgres password=postgres dbname=github.com/notweuz/tegami-server port=5432 sslmode=disable"
	defaultArgon2Threads = 4
	defaultArgon2Memory  = 6 * 1024
	defaultExposeSwagger = false
	defaultGinMode       = "debug"
	defaultArgon2SaltLen = 16
	defaultArgon2KeyLen  = 32
	defaultArgon2Time    = 3
)

type Config struct {
	DatabaseDSN   string `mapstructure:"DATABASE_DSN" validate:"required"`
	JWTSecret     string `mapstructure:"JWT_SECRET" validate:"required"`
	LogLevel      string `mapstructure:"LOG_LEVEL" validate:"oneof=trace debug info warn error fatal panic disabled"`
	AppPort       int    `mapstructure:"APP_PORT" validate:"min=1,max=65535"`
	GinMode       string `mapstructure:"GIN_MODE" validate:"oneof=debug release test"`
	ExposeSwagger bool   `mapstructure:"EXPOSE_SWAGGER" validate:"required"`
	Argon2Threads uint8  `mapstructure:"ARGON2_THREADS" validate:"min=1,max=65535"`
	Argon2Memory  uint32 `mapstructure:"ARGON2_MEMORY" validate:"min=1024"`
	Argon2SaltLen uint32 `mapstructure:"ARGON2_SALT_LEN" validate:"min=8"`
	Argon2KeyLen  uint32 `mapstructure:"ARGON2_KEY_LEN" validate:"min=16"`
	Argon2Time    uint32 `mapstructure:"ARGON2_TIME" validate:"min=1"`
}

func New(path string) (*Config, error) {
	v := viper.New()

	v.SetConfigFile(filepath.Join(path, ".env"))
	v.SetConfigType("env")
	v.AutomaticEnv()

	v.SetDefault("LOG_LEVEL", defaultLogLevel)
	v.SetDefault("APP_PORT", defaultAppPort)
	v.SetDefault("JWT_SECRET", defaultJWTSecret)
	v.SetDefault("DATABASE_DSN", defaultDatabaseDSN)
	v.SetDefault("GIN_MODE", defaultGinMode)
	v.SetDefault("EXPOSE_SWAGGER", defaultExposeSwagger)
	v.SetDefault("ARGON2_THREADS", defaultArgon2Threads)
	v.SetDefault("ARGON2_MEMORY", defaultArgon2Memory)
	v.SetDefault("ARGON2_SALT_LEN", defaultArgon2SaltLen)
	v.SetDefault("ARGON2_KEY_LEN", defaultArgon2KeyLen)
	v.SetDefault("ARGON2_TIME", defaultArgon2Time)

	err := v.ReadInConfig()
	if err != nil {
		log.Error().Err(err).Msg("couldn't read config from file")
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	validate := validator.New()

	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		return field.Tag.Get("mapstructure")
	})

	if err := validate.Struct(c); err != nil {
		return err
	}

	if c.GinMode == gin.ReleaseMode && (c.JWTSecret == defaultJWTSecret || len(c.JWTSecret) < minJWTSecretLen) {
		return fmt.Errorf("JWT_SECRET must be a random string of at least %d characters in release mode", minJWTSecretLen)
	}

	return nil
}
