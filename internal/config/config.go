package bookingconfig

import (
	"flag"
	"github.com/ilyakaznacheev/cleanenv"
	"os"
	"time"
)

type Config struct {
	Env                string        `yaml:"env"`
	TokenTTL           time.Duration `yaml:"token_ttl"`
	DBConnectionString string        `yaml:"db_connection"`
	JWTKey             string        `yaml:"jwt_key"`
	HttpPort           string        `yaml:"http_port"`
	HttpAddress        string        `yaml:"http_address"`
}

func MustLoad() *Config {
	path := fetchConfigPath()
	if path == "" {
		panic("config file path is empty")
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		panic("config file not found")
	}
	var cfg Config

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		panic("Failed to read config file " + err.Error())
	}

	return &cfg
}

func fetchConfigPath() string {

	var res string

	flag.StringVar(&res, "config", "", "path to config file")
	flag.Parse()
	if res == "" {
		res = os.Getenv("CONFIG_PATH")
	}
	return res
}
