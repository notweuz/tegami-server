package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/notweuz/tegami-server/internal/config"
	"github.com/notweuz/tegami-server/internal/platform/logger"
	"github.com/notweuz/tegami-server/internal/transport"

	"github.com/rs/zerolog/log"
)

type Server interface {
	Start()
	Shutdown()
}

func Run(cfg *config.Config) error {
	logger.Setup(cfg)
	log.Info().Msg("starting server")

	srv, err := transport.New(cfg)
	if err != nil {
		return fmt.Errorf("failed to create server: %w", err)
	}
	srv.Start()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Debug().Msg("waiting for shutdown signal")
	<-ctx.Done()

	srv.Shutdown()
	return nil
}
