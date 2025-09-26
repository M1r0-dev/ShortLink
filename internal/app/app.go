package app

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/M1r0-dev/ShortLink/config"
	controller "github.com/M1r0-dev/ShortLink/internal/controller/http"
	"github.com/M1r0-dev/ShortLink/internal/controller/http/handlers"
	"github.com/M1r0-dev/ShortLink/internal/repo/persistent"
	"github.com/M1r0-dev/ShortLink/internal/usecase/service"
	httpserver "github.com/M1r0-dev/ShortLink/pkg/http"
	"github.com/M1r0-dev/ShortLink/pkg/postgres"
)

func Run(cfg *config.Config) {
	pg, err := postgres.New(cfg.PG.URL, postgres.MaxPoolSize(cfg.PG.PoolMax))
	if err != nil {
		log.Fatal("Error while initializing pg connection: %w", err)
	}

	defer pg.Close()

	linkservice := service.New(
		persistent.New(pg),
		cfg.BaseURL.URL,
	)
	addr := ":" + cfg.HTTP.Port
	httpServ := httpserver.New(httpserver.WithAddress(addr))
	linkcontroller := handlers.NewLinkController(linkservice)
	controller.SetupRouter(httpServ.Router(), linkcontroller)

	httpServ.Start()

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		fmt.Printf("app - Run - signal: %s\n", s.String())
	case err = <-httpServ.Notify():
		log.Fatal("app - Run - httpServer.Notify: %w", err)
	}

	err = httpServ.Shutdown()
	if err != nil {
		log.Fatal("app - Run - httpServer.Shutdown: %w", err)
	}

}
