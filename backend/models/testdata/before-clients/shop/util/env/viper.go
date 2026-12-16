package env

import (
	"fmt"

	"github.com/spf13/viper"
	"github.com/vologzhan/shop/repository"
)

func ReadPath(path string) error {
	viper.SetConfigType("env")
	viper.SetConfigFile(path)

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("read config: %w", err)
	}

	return nil
}

func Postgres() repository.Config {
	return repository.Config{
		Host:     viper.GetString("POSTGRES_HOST"),
		Port:     viper.GetString("POSTGRES_PORT"),
		Database: viper.GetString("POSTGRES_DATABASE"),
		User:     viper.GetString("POSTGRES_USER"),
		Password: viper.GetString("POSTGRES_PASSWORD"),
	}
}

func MigrationsDir() string {
	return viper.GetString("MIGRATIONS_DIR")
}

func HttpPort() string {
	return viper.GetString("HTTP_PORT")
}
