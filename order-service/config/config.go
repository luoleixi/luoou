package config

import (
	"github.com/spf13/viper"
	"log"
	"luoou/infra-client/mq"
	"luoou/infra-client/mysql"
	"luoou/infra-client/redis"
)

type Config struct {
	Server  Server       `mapstructure:"Server"`
	Kafka   mq.Config    `mapstructure:"kafka"`
	Redis   redis.Config `mapstructure:"redis"`
	Mysql   mysql.Config `mapstructure:"mysql"`
	Seckill Seckill      `mapstructure:"seckill"`
}

type Server struct {
	Port   string `mapstructure:"port"`
	Name   string `mapstructure:"name"`
	NodeId int64  `mapstructure:"node_id"`
}

type Seckill struct {
	OrderTopic      string `mapstructure:"order_topic"`
	OrderGroup      string `mapstructure:"order_group"`
	MaxQuantity     int    `mapstructure:"max_quantity"`
	InventoryDeduct string `mapstructure:"inventory_deduct"`
}

var Global *Config

func Init() {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./order-service/config")
	v.AddConfigPath(".")
	if err := v.ReadInConfig(); err != nil {
		log.Fatalln("failed to read config file: %w", err)
	}
	if err := v.Unmarshal(&Global); err != nil {
		log.Fatalln("failed to unmarshal config: %v", err)
	}
	log.Printf("Config Loaded: Server Port %s, Name %s\n", Global.Server.Port, Global.Server.Name)
}
