package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"

	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/app"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/config"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/database"

	_ "github.com/rana-touseef11/go-chi-feature-based-starter-codes/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Opan Shop API
// @version v1
// @BasePath  /api/v1
// @securityDefinitions.apikey BearerAuth
// @name Authorization
// @in header
func main() {
	// load config
	cfg := config.ConfigLoad()

	// load DB
	db_url := database.NewDBConn(cfg.DB_URL)

	// load router
	r := chi.NewRouter()
	r.Use(httprate.LimitByIP(99, time.Minute))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Ok!"))
	})

	api := chi.NewRouter()

	a := app.NewApp(db_url)
	a.RegiterRoutes(api)

	if cfg.ENV != "prod" {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

	r.Mount("/api/v1", api)

	// load server
	load_server(cfg, r)
}

func load_server(cfg *config.Config, r *chi.Mux) {
	fiveSec := time.Second * 5
	tenSec := fiveSec * 10
	server := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      r,
		ReadTimeout:  fiveSec,
		WriteTimeout: tenSec,
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Print("Server started...", server.Addr)
		err := server.ListenAndServe()
		if err != nil {
			log.Fatalf("Server setup err: %v", err)
		}
	}()

	<-done

	ctx, cancel := context.WithTimeout(context.Background(), fiveSec)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Server Failed to shutdown", slog.String("Error", err.Error()))
	}
}
