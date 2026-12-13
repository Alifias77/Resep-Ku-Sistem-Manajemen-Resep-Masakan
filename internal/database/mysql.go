package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"time"

	"github.com/go-sql-driver/mysql"
	"resepku/internal/config"
)

// BukaMySQL membuka pool koneksi MySQL dan memverifikasi koneksi dengan PingContext.
func BukaMySQL(cfg *config.Konfigurasi) (*sql.DB, error) {
	cfgMySQL := mysql.NewConfig()
	cfgMySQL.User = cfg.UserDB
	cfgMySQL.Passwd = cfg.PasswordDB
	cfgMySQL.Net = "tcp"
	cfgMySQL.Addr = net.JoinHostPort(cfg.HostDB, cfg.PortDB)
	cfgMySQL.DBName = cfg.NamaDB
	cfgMySQL.ParseTime = true
	cfgMySQL.Loc = time.Local
	cfgMySQL.Params = map[string]string{
		"charset": "utf8mb4",
	}

	db, err := sql.Open("mysql", cfgMySQL.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi mysql: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, batal := context.WithTimeout(context.Background(), 5*time.Second)
	defer batal()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("gagal ping database mysql: %w", err)
	}

	return db, nil
}
