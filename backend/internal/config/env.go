package config

import (
	"github.com/spf13/viper"
)

func LoadConfig() Config {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv() // читает переменные из окружения

	if err := viper.ReadInConfig(); err != nil {
		panic("cannot load config: " + err.Error())
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		panic("cannot unmarshal config: " + err.Error())
	}

	Cfg = cfg
	return cfg
}
