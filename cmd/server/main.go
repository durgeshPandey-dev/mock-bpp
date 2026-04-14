package main

import (
	"log"
	"net/http"
	"os"

	"github.com/beckn-one/mock-bpp/internal/callback"
	"github.com/beckn-one/mock-bpp/internal/config"
	"github.com/beckn-one/mock-bpp/internal/generator"
	"github.com/beckn-one/mock-bpp/internal/handler"
	"github.com/beckn-one/mock-bpp/internal/state"
)

func main() {
	// Load config (CONFIG_FILE env var takes priority over arg default)
	configPath := os.Getenv("CONFIG_FILE")
	if configPath == "" {
		configPath = "config/config.yaml"
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	log.Printf("mock-bpp-dynamic starting on %s", cfg.Server.Port)
	log.Printf("callback: enabled=%v base_uri=%s delay_ms=%d",
		cfg.Callback.Enabled, cfg.Callback.BaseURI, cfg.Callback.DelayMs)

	// Wire dependencies
	store := state.New()
	gen := generator.New(cfg, store)
	sender := callback.New(cfg, gen)
	h := handler.New(sender)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	if err := http.ListenAndServe(cfg.Server.Port, mux); err != nil {
		log.Fatalf("server: %v", err)
	}
}
