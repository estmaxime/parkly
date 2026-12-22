// Command user runs the user service.
package main

import (
	"flag"
	"log"

	"github.com/estmaxime/parkly/services/user/internal/app"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "path to the YAML config file")

	flag.Parse()

	a, err := app.New(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	a.Run()
}
