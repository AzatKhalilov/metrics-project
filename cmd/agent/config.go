package main

import (
	"flag"
)

type Config struct {
	addr           string
	pollInterval   int
	reportInterval int
}

var AppConfig = Config{}

func parseFlags() {
	flag.StringVar(&AppConfig.addr, "a", "http://localhost:8080", "address and port to run server")
	flag.IntVar(&AppConfig.pollInterval, "p", 2, "poll interval")
	flag.IntVar(&AppConfig.reportInterval, "r", 10, "report interval")

	flag.Parse()
}
