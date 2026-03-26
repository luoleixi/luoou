package config

import (
	"github.com/spf13/viper"
	"log"
	"luoou/infra-client/mysql"
	"luoou/infra-client/redis"
)

type Config struct {
	Server  Server       `mapstructure:"Server"`
	Redis   redis.Config `mapstructure:"redis"`
	Mysql   mysql.Config `mapstructure:"mysql"`
	Seckill Seckill      `mapstructure:"seckill"`
}

type Server struct {
	Port string `mapstructure:"port"`
	Name string `mapstructure:"name"`
}

type Seckill struct {
	TokenSalt  string `mapstructure:"token_salt"`
	UrlTimeOut int    `mapstructure:"url_time_out"`
}

var Global *Config

func Init() {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./promo-service/config")
	if err := v.ReadInConfig(); err != nil {
		log.Fatalln("failed to read config file: %w", err)
	}
	if err := v.Unmarshal(&Global); err != nil {
		log.Fatalln("failed to unmarshal config: %v", err)
	}
	log.Println("Config Loaded: Server Port %s, Name %s\n", Global.Server.Port, Global.Server.Name)
}
