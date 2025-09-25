// entry point of microservice
package main

import (
	"log"

	"github.com/M1r0-dev/ShortLink/config"
	"github.com/M1r0-dev/ShortLink/internal/app"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	app.Run(cfg)
}
