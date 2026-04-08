package main

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hyperneutr0n/go-service-template/internal/domain/healthz"
	"github.com/hyperneutr0n/go-service-template/internal/domain/user"
	"github.com/hyperneutr0n/go-service-template/internal/middleware"
	"github.com/hyperneutr0n/go-service-template/internal/response"
)

func RegisterRoutes(pool *pgxpool.Pool, logger *slog.Logger, tokenSecret string) http.Handler {
	// 1. Wire up all domain
	userRepo := user.New(pool)
	userService := user.NewService(userRepo, logger, tokenSecret)
	userHandler := user.NewHandler(userService)

	healthzHandler := healthz.NewHandler(pool)

	// 2. Define middleware stack
	// protectedStack := middleware.CreateStack(
	// 	middleware.LogRequest,
	// 	middleware.CORS,
	// 	middleware.RequireAuth(tokenSecret),
	// )

	publicStack := middleware.CreateStack(
		middleware.LogRequest,
		middleware.CORS,
	)

	// 3. Create router and define the routes
	mux := http.NewServeMux()

	mux.Handle("GET /api/healthz", publicStack(response.Make(healthzHandler.HandleHealthz)))

	mux.Handle("POST /api/login", publicStack(response.Make(userHandler.HandleLogin)))
	mux.Handle("POST /api/users", publicStack(response.Make(userHandler.HandleRegister)))
	mux.Handle("POST /api/refresh", publicStack(response.Make(userHandler.HandleRefresh)))
	mux.Handle("POST /api/revoke", publicStack(response.Make(userHandler.HandleRevoke)))
	return mux
}
