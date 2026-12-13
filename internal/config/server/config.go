package config

import (
	"flag"
	"fmt"
	"os"

	projectNet "github.com/AzatKhalilov/metrics-project/internal/net"
)

type Config struct {
	Addr projectNet.NetAddress
}

func New() *Config {
	config := Config{
		Addr: projectNet.NetAddress{
			Port: 8080,
		},
	}
	if addr := os.Getenv("ADDRESS"); addr != "" {
		if err := config.Addr.Set(addr); err != nil {
			panic(fmt.Sprintf("ошибка в переменной окружения ADDRESS (%q): %v", addr, err))
		}
	}
	flag.Var(&config.Addr, "a", "address and port to run server")
	return &config
}
