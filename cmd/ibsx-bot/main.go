package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/warmulti/ibsx-bot/internal/bot"
	"github.com/warmulti/ibsx-bot/internal/config"
	"github.com/warmulti/ibsx-bot/internal/kicker"
	"github.com/warmulti/ibsx-bot/internal/store"
	"github.com/warmulti/ibsx-bot/internal/xui"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[IBSX-BOT] ")

	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is not set. Copy .env.example to .env and configure your IBS-Next PostgreSQL connection.")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Connect to remote IBS-Next PostgreSQL with startup retry (handles brief WAN hiccups on boot)
	var st *store.PostgresStore
	var err error
	for attempt := 1; attempt <= 10; attempt++ {
		connCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		st, err = store.NewPostgresStore(connCtx, cfg.DatabaseURL)
		cancel()
		if err == nil {
			break
		}
		log.Printf("waiting for IBS-Next PostgreSQL (attempt %d/10): %v", attempt, err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
	if err != nil {
		log.Fatalf("could not connect to IBS-Next PostgreSQL: %v", err)
	}
	defer st.Close()
	log.Println("Connected to IBS-Next PostgreSQL database successfully")

	xuiMgr := xui.NewManager(st)
	kickMgr := kicker.NewRemoteKicker(st, cfg.IBSAPIURL, cfg.IBSAPIUser, cfg.IBSAPIPass)
	botMgr := bot.NewManager(cfg, st, xuiMgr, kickMgr)

	// Optional lightweight /health HTTP server for Docker / Uptime Kuma monitoring
	if cfg.HealthAddr != "" && cfg.HealthAddr != "off" {
		mux := http.NewServeMux()
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			dbOK := st.Ping(r.Context()) == nil
			stMap := botMgr.Status()
			stMap["db_ok"] = dbOK
			stMap["service"] = "ibsx-bot"
			stMap["time"] = time.Now().UTC()
			code := http.StatusOK
			if !dbOK {
				code = http.StatusServiceUnavailable
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(stMap)
		})
		srv := &http.Server{Addr: cfg.HealthAddr, Handler: mux}
		go func() {
			log.Printf("Health endpoint listening on %s/health", cfg.HealthAddr)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Printf("health server warning: %v", err)
			}
		}()
		go func() {
			<-ctx.Done()
			shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = srv.Shutdown(shCtx)
		}()
	}

	// Run standalone Telegram Bot loop (blocks until SIGINT/SIGTERM)
	botMgr.Run(ctx)
	log.Println("IBSX-BOT stopped cleanly.")
}
