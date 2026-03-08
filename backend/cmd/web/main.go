package main

import (
	"flag"
	"log"
	"parkly-backend/internal/app"
)

var configPath = flag.String("config", "", "Use to specify path to config file")

func main() {
	flag.Parse()
	application, err := app.InitApp(*configPath)
	if err != nil {
		log.Fatal("failed to setup application: ", err.Error())
	}

	application.Run()
}
