package config

import (
	"strings"
	"sync"

	"github.com/spf13/viper"
)

type AppConfig struct {
	App struct {
		Port           int    `mapstructure:"port"`
		Secret         string `mapstructure:"secret"`
		FirstTimeSetup bool   `mapstructure:"first_time_setup"`
	} `mapstructure:"app"`
	DB struct {
		provider string `mapstructure:"provider"`
	}
}

var (
	lock     = &sync.Mutex{}
	instance *AppConfig
)

func Get() (*AppConfig, error) {
	var err error
	if instance == nil {
		lock.Lock()
		defer lock.Unlock()
		instance, err = Load()
	}
	return instance, err
}

func Load() (*AppConfig, error) {
	viper.SetConfigName("Config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	viper.AutomaticEnv()
	viper.SetEnvPrefix("env")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	err := viper.ReadInConfig()

	if err != nil {
		return nil, err
	}

	var config AppConfig

	err = viper.Unmarshal(&config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}
