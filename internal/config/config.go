package config

import (
	"flag"
	"log"
	"os"
	"github.com/ilyakaznacheev/cleanenv"
)

type HttpServer struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type Config struct {
	Env        string `yaml:"env" env-default:"production"`
	HttpServer `yaml:"http_server"`
	MongoURI   string `yaml:"mongo_uri" env-required:"true"`
	DBName	 string `yaml:"db_name" env-default:"go_db"`
}

func LoadConfig() *Config {
	var configPath string
	configPath = os.Getenv("CONFIG_PATH")

	if configPath == "" {
		flags := flag.String("config", "", "Path to config file")
		flag.Parse()

		configPath = *flags
	}

	if configPath == "" {
		log.Fatal("Config path is not set")
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err){
		log.Fatalf("Config file does not exist at path: %s", configPath)
	}

	var cfg Config

	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatalf("Failed to read config: %v", err)
	}
	return &cfg

}