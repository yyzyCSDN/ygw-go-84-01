package main

import "flag"

type Config struct {
	Addr    string
	DataDir string
}

func parseConfig() Config {
	var cfg Config
	flag.StringVar(&cfg.Addr, "addr", "127.0.0.1:8090", "listen address")
	flag.StringVar(&cfg.DataDir, "dir", "./data", "data directory")
	flag.Parse()
	return cfg
}
