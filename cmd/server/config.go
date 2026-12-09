package main

import (
	"flag"
)

type Config struct {
	addr string
}

var AppConfig = Config{}

func parseFlags() {
	flag.StringVar(&AppConfig.addr, "a", ":8080", "address and port to run server")
	flag.Parse()
}
