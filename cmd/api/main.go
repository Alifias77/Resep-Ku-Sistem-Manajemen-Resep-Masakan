package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"resepku/internal/config"
	"resepku/internal/database"
	"resepku/internal/router"
)

func main() {
	cfg, err := config.Muat()
	if err != nil {
		log.Fatalf("gagal memuat konfigurasi: %v", err)
	}

	db, err := database.BukaMySQL(cfg)
	if err != nil {
		log.Fatalf("gagal terhubung ke database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("gagal menutup koneksi database: %v", err)
		}
	}()

	server := &http.Server{
		Addr:         ":" + cfg.PortAplikasi,
		Handler:      router.Baru(db, cfg),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, hentikan := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer hentikan()

	go func() {
		log.Printf("server API ResepKu berjalan di port %s", cfg.PortAplikasi)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("error server: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("menghentikan server...")

	ctxTutup, batal := context.WithTimeout(context.Background(), 5*time.Second)
	defer batal()

	if err := server.Shutdown(ctxTutup); err != nil {
		log.Printf("gagal menghentikan server secara halus: %v", err)
	}
}
