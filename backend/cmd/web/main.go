package main

import (
	"flag"
	"github.com/PureTeamLead/parkly/internal/app"
	"log"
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
