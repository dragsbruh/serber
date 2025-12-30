package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/dragsbruh/serber/internal/api"
	"github.com/dragsbruh/serber/internal/config"
	"github.com/dragsbruh/serber/internal/storage"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
)

func main() {
	log.Logger = log.Logger.Output(zerolog.NewConsoleWriter()).Level(zerolog.DebugLevel)

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("error loading config")
	}

	storage := storage.NewStorage(cfg)
	if err := storage.Update(); err != nil {
		log.Fatal().Err(err).Msg("error seeding initial files")
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	server := http.Server{
		Addr:    cfg.Addr,
		Handler: api.Router(cfg, storage),
	}

	eg := errgroup.Group{}

	eg.Go(func() error {
		log.Info().Str("addr", cfg.Addr).Msg("listening on address")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server error: %w", err)
		}
		return nil
	})

	eg.Go(func() error {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		log.Warn().Msg("shutting down")
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown error: %w", err)
		}

		return nil
	})

	eg.Go(func() error {
		log.Info().Msg("starting file watcher")
		if err := storage.WatchDaemon(ctx); err != nil {
			return fmt.Errorf("storage daemon error: %w", err)
		}
		return nil
	})

	if err := eg.Wait(); err != nil && !errors.Is(err, context.Canceled) {
		log.Error().Msg(err.Error())
	}
}
