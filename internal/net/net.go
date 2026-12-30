package net

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

type NetAddress struct {
	Host   string
	Port   int
	Scheme string
}

func (a *NetAddress) String() string {

	if a.Port == 0 {
		return ""
	}
	addr := net.JoinHostPort(a.Host, strconv.Itoa(a.Port))
	if a.Scheme != "" {
		return a.Scheme + "://" + addr
	}
	return addr
}

func (a *NetAddress) Set(value string) error {
	v := strings.TrimSpace(value)
	if strings.Contains(v, "://") {
		url, err := url.Parse(v)
		if err != nil {
			return fmt.Errorf("неверный формат URL: %w", err)
		}
		if url.Scheme != "http" && url.Scheme != "https" {
			return fmt.Errorf("неподдерживаемый протокол %q (ожидается http или https)", url.Scheme)
		}
		if url.Path != "" && url.Path != "/" {
			return errors.New("адрес не должен содержать путь")
		}
		a.Scheme = url.Scheme
		v = url.Host
	} else {
		a.Scheme = "http"
	}
	host, portStr, err := net.SplitHostPort(v)
	if err != nil {
		return fmt.Errorf("неверный формат адреса (ожидается [хост]:порт): %w", err)
	}

	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return errors.New("порт должен быть числом от 1 до 65535")
	}

	a.Host = host
	a.Port = port

	return nil
}
