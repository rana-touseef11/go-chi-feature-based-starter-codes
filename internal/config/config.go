package config

import (
	"log"
	"net"
	"strconv"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTP_Server struct {
	HOST string `env:"HOST"`
	PORT int    `env:"PORT" env-default:"3001"`
}

type Config struct {
	ENV        string `env:"APP_ENV" env-default:"prod"`
	DB_URL     string `env:"DB_URL" env-required:"true"`
	SECRET_KEY string `env:"SECRET_KEY" env-required:"true"`

	HTTP_Server
}

func ConfigLoad() *Config {
	ENVLoad()

	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		log.Fatal("err in Config: ", err)
	}

	return &cfg
}

func (s *HTTP_Server) Addr() string {
	return net.JoinHostPort(s.HOST, strconv.Itoa(s.PORT))
}
