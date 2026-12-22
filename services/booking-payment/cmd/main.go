// Command booking-payment runs the booking-payment service.
package main

import (
	"flag"
	"log"

	"github.com/estmaxime/parkly/services/booking-payment/internal/app"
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
