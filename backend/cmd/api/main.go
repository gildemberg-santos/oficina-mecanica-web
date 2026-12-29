// Command api sobe a API da oficina.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/oficina-mecanica/web/internal/config"
	"github.com/oficina-mecanica/web/internal/httpapi"
	"github.com/oficina-mecanica/web/internal/platform/whatsapp"
	"github.com/oficina-mecanica/web/internal/repository"
	"github.com/oficina-mecanica/web/internal/service"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("api stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, closeDB, err := repository.Connect(ctx, cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		return err
	}
	defer func() { _ = closeDB(context.Background()) }()

	store := repository.NewStore(db)
	svc := service.New(store)
	if cfg.WhatsAppCompanyID != "" {
		svc.UseMessenger(cfg.WhatsAppCompanyID, whatsapp.New(whatsapp.DefaultBaseURL, cfg.WhatsAppPhoneNumberID, cfg.WhatsAppAccessToken))
		slog.Info("automatic whatsapp messages enabled")
	}
	// Antes dos índices: bancos de instalação única ganham uma empresa.
	if migrated, err := svc.Migrate(ctx); err != nil {
		return err
	} else if migrated {
		slog.Info("existing data moved to the default company")
	}
	// Os índices únicos sustentam regras de negócio: sem eles a API não sobe.
	if err := store.EnsureIndexes(ctx); err != nil {
		return err
	}
	if err := svc.BootstrapAdmin(ctx, cfg.BootstrapName, cfg.BootstrapEmail, cfg.BootstrapPassword); err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.NewRouter(cfg, svc, store),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      35 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	failed := make(chan error, 1)
	go func() {
		slog.Info("api listening", "port", cfg.Port, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			failed <- err
		}
	}()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
