package main

import (
	"simplewallet/configs"
	"simplewallet/internal/server"
)

func main() {
	config := configs.LoadConfig()
	server := server.New(config)
	server.Run()
}
