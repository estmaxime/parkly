package main

import (
	"flag"

	"github.com/estmaxime/parkly/internal/app"
)

var configPath = flag.String("config", "", "Use to specify path to config file")

func main() {
	flag.Parse()
	parkly := app.New(*configPath)
	parkly.Run()
}
