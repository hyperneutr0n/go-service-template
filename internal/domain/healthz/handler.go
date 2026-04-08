package healthz

import (
	"context"
	"net/http"
	"time"

	"github.com/hyperneutr0n/go-service-template/internal/response"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{
		pool: pool,
	}
}

type HealthResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Stats   *DatabaseStats `json:"stats,omitempty"`
}

type DatabaseStats struct {
	TotalCons     int32 `json:"total_connections"`
	AcquiredConns int32 `json:"acquired_connections"`
	IdleConns     int32 `json:"idle_connections"`
	Constructing  int32 `json:"constructing_connections"`
	MaxConns      int32 `json:"max_connections"`
}

func (h *Handler) HandleHealthz(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err := h.pool.Ping(ctx)
	if err != nil {
		return response.APIErr{
			StatusCode: http.StatusServiceUnavailable,
			Message:    "Database connection down",
			Details:    map[string]string{"error": err.Error()},
		}
	}

	poolStats := h.pool.Stat()
	stats := &DatabaseStats{
		TotalCons:     poolStats.TotalConns(),
		AcquiredConns: poolStats.AcquiredConns(),
		IdleConns:     poolStats.IdleConns(),
		Constructing:  poolStats.ConstructingConns(),
		MaxConns:      poolStats.MaxConns(),
	}

	message := "Server up and running normally"

	if stats.MaxConns > 0 {
		usageRatio := float64(stats.AcquiredConns) / float64(stats.MaxConns)
		if usageRatio > 0.8 {
			message = "Warning: Database connection pool is nearing maximum capacity"
		}
	}

	if stats.Constructing > 10 {
		message = "Warning: High volume of new connections being constructed, potential connection churn"
	}

	return response.SendJSON(w, http.StatusOK, HealthResponse{
		Status:  "up",
		Message: message,
		Stats:   stats,
	})
}
