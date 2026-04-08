package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hyperneutr0n/go-service-template/internal/config"
	"github.com/hyperneutr0n/go-service-template/internal/database"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Stdout, os.Stderr); err != nil {
		log.Fatalf("%v", err)
	}
}

func run(ctx context.Context, stdout, stderr io.Writer) error {
	// 1. Setup Default Logger
	slog.SetDefault(slog.New(slog.NewTextHandler(stderr, nil)))

	// 2. Load config
	cfg := config.LoadConfig()

	// 3. Change logger based on environment
	logger := NewLogger(cfg.Environment, stdout)
	slog.SetDefault(logger)

	slog.Info("Config successfully loaded")

	// 4. Running migration
	shouldMigrate := flag.Bool("migrate", false, "Run database migration and exit")
	flag.Parse()

	if *shouldMigrate {
		slog.Info("Running database migration")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := database.RunMigrations(ctx, cfg.DSN); err != nil {
			slog.Error("Migration failed", slog.String("error", err.Error()))
			return err
		}

		slog.Info("Migrations completed successfully")
		return nil
	}

	// 5. Initialize PG Pool
	pool, err := database.NewPostgresPool(ctx, cfg.DSN)
	if err != nil {
		slog.Error("Database connection failed", slog.String("error", err.Error()))
		return err
	}
	defer pool.Close()

	// 6. Register routes
	handler := RegisterRoutes(pool, logger, cfg.TokenSecret)

	// 7. Create server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  time.Minute,
	}

	// 8. Run the server in goroutine with graceful shutdown
	srvErr := make(chan error, 1)

	go func() {
		slog.Info("Server is starting", slog.Int("port", cfg.Port))
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			srvErr <- err
		}
	}()
	select {
	case err := <-srvErr:
		return fmt.Errorf("server error: %w", err)
	case <-ctx.Done():
		slog.Info("Shutdown signal received, starting graceful shutdown...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("Error shutting down http server", slog.String("error", err.Error()))
		return err
	}

	slog.Info("Server shut down cleanly")
	return nil
}
