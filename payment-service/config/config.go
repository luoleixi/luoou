package config

import (
	"github.com/spf13/viper"
	"log"
	"luoou/infra-client/mq"
	"luoou/infra-client/mysql"
	"luoou/infra-client/redis"
)

type Config struct {
	Server       Server       `mapstructure:"Server"`
	Kafka        mq.Config    `mapstructure:"kafka"`
	Redis        redis.Config `mapstructure:"redis"`
	Mysql        mysql.Config `mapstructure:"mysql"`
	AlipayConfig AlipayConfig `mapstructure:"alipay"`
	Payment      Payment      `mapstructure:"payment"`
}

type Server struct {
	Port string `mapstructure:"port"`
	Name string `mapstructure:"name"`
}

type Payment struct {
	PaymentTopic string `mapstructure:"payment_topic"`
	PaymentGroup string `mapstructure:"payment_group"`
}

type AlipayConfig struct {
	AppID      string `mapstructure:"app_id"`
	PrivateKey string `mapstructure:"private_key"`
	PublicKey  string `mapstructure:"public_key"`
	NotifyUrl  string `mapstructure:"notify_url"` //支付成功后的回调地址
	GatewayURL string `mapstructure:"gateway_url"`
}

var Global *Config

func Init() {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./payment-service/config")
	v.AddConfigPath(".")
	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("failed to read config file: %v\n", err)
	}
	if err := v.Unmarshal(&Global); err != nil {
		log.Fatalln("failed to unmarshal config: %v", err)
	}
	log.Printf("Config Loaded: Server Port %s, Name %s\n", Global.Server.Port, Global.Server.Name)
}
