package main

import (
	"log"
	"net/http"

	"cdn/internal/config"
	"cdn/internal/handler"
	"cdn/internal/minio"
	"cdn/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	store, err := minio.NewClient(cfg)
	if err != nil {
		log.Fatalf("init minio client: %v", err)
	}

	assetSvc := service.NewAssetService(store)
	assetHandler := handler.NewAssetHandler(assetSvc, cfg.MinIOKeyPrefix)

	mux := http.NewServeMux()
	mux.Handle("/assets/", assetHandler)

	server := &http.Server{
		Addr:         cfg.Addr(),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
		Handler:      mux,
	}

	log.Printf("asset-server listening on %s", cfg.Addr())
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
