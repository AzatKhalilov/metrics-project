package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	projectNet "github.com/AzatKhalilov/metrics-project/internal/net"
)

type Config struct {
	Addr           projectNet.NetAddress
	PollInterval   int
	ReportInterval int
}

func New(args []string) (Config, error) {
	config := Config{
		Addr: projectNet.NetAddress{
			Scheme: "http",
			Host:   "localhost",
			Port:   8080,
		},
		PollInterval:   2,
		ReportInterval: 10,
	}

	fs := flag.NewFlagSet("agent", flag.ContinueOnError)

	fs.Var(&config.Addr, "a", "address and port to run server")
	fs.IntVar(&config.PollInterval, "p", 2, "poll interval")
	fs.IntVar(&config.ReportInterval, "r", 10, "report interval")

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

	if repInterval := os.Getenv("REPORT_INTERVAL"); repInterval != "" {
		val, err := strconv.ParseInt(repInterval, 10, 64)
		if err != nil {
			return Config{}, err
		}
		config.ReportInterval = int(val)
	}
	if pollInterval := os.Getenv("POLL_INTERVAL"); pollInterval != "" {
		val, err := strconv.ParseInt(pollInterval, 10, 64)
		if err != nil {
			return Config{}, err
		}
		config.PollInterval = int(val)
	}
	return config, nil
}
