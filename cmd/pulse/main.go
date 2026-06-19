package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pulse/internal/admin"
	"pulse/internal/backend"
	"pulse/internal/balancer"
	"pulse/internal/config"
	"pulse/internal/health"
)

func main() {
	cfgPath := flag.String("config", "config.json", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	pool, err := backend.NewPool(cfg.Backends)
	if err != nil {
		log.Fatalf("backends: %v", err)
	}

	strategy, err := balancer.NewStrategy(cfg.Strategy)
	if err != nil {
		log.Fatalf("strategy: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	health.New(pool, health.Options{
		Interval: time.Duration(cfg.HealthCheck.IntervalSeconds) * time.Second,
		Timeout:  time.Duration(cfg.HealthCheck.TimeoutSeconds) * time.Second,
		Path:     cfg.HealthCheck.Path,
	}).Start(ctx)

	proxySrv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: balancer.New(pool, strategy),
	}
	adminSrv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.AdminPort),
		Handler: admin.Handler(pool),
	}

	go serve(proxySrv, fmt.Sprintf("pulse listening on :%d (strategy=%s, backends=%d)",
		cfg.Port, strategy.Name(), len(pool.Backends())))
	go serve(adminSrv, fmt.Sprintf("admin endpoints on :%d (/stats, /healthz)", cfg.AdminPort))

	<-ctx.Done()
	log.Println("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = proxySrv.Shutdown(shutdownCtx)
	_ = adminSrv.Shutdown(shutdownCtx)
}

func serve(srv *http.Server, banner string) {
	log.Println(banner)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("%s: %v", srv.Addr, err)
	}
}
