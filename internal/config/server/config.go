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

func New(args []string) (Config, error) {
	config := Config{
		Addr: projectNet.NetAddress{
			Port: 8080,
		},
	}

	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.Var(&config.Addr, "a", "address and port to run server")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	if fs.NArg() > 0 {
		return Config{}, fmt.Errorf("неизвестные аргументы: %v", fs.Args())
	}

	if addr := os.Getenv("ADDRESS"); addr != "" {
		if err := config.Addr.Set(addr); err != nil {
			return Config{}, fmt.Errorf("ошибка в переменной окружения ADDRESS (%q): %v", addr, err)
		}
	}

	return config, nil
}
