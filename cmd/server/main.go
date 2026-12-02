package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"serveralive/internal/agentserver"
	"serveralive/internal/api"
	"serveralive/internal/auth"
	"serveralive/internal/config"
	"serveralive/internal/database"
	"serveralive/internal/hub"
	"serveralive/internal/prober"
)

func main() {
	cfg := config.Load()

	if cfg.Healthcheck {
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/healthz", cfg.UIPort))
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		_ = resp.Body.Close()
		os.Exit(0)
	}

	store, err := database.Open(cfg.DataDir)
	if err != nil {
		log.Fatalf("[serveralive] failed to open database: %v", err)
	}
	defer store.Close()

	jwtSecret := cfg.JWTSecret
	if jwtSecret == "" {
		jwtSecret, _ = store.GetRawSetting("jwt_secret")
	}

	authSvc := auth.NewService(jwtSecret)
	eventHub := hub.New()
	proberSvc := prober.New(store, eventHub)
	agentSrv := agentserver.New(cfg.AgentPort, store, eventHub)
	apiSrv := api.New(cfg, store, authSvc, eventHub, proberSvc, agentSrv)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start periodic Web UI service reachability prober
	go proberSvc.Start(ctx)

	// Start dedicated Agent status receiver (default :10101)
	go func() {
		if err := agentSrv.Start(ctx); err != nil {
			log.Fatalf("[serveralive] agent receiver failed on :%d: %v", cfg.AgentPort, err)
		}
	}()

	// Start Web UI & Management HTTP server (default :10100)
	httpSrv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.UIPort),
		Handler:           apiSrv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()

	log.Printf("[serveralive] Web UI listening on http://0.0.0.0:%d (data: %s)", cfg.UIPort, cfg.DataDir)
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("[serveralive] Web UI server failed on :%d: %v", cfg.UIPort, err)
	}
}
