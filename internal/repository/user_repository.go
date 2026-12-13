package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"resepku/internal/model"
)

// RepositoriPengguna mendefinisikan operasi database untuk akun pengguna.
type RepositoriPengguna interface {
	Buat(ctx context.Context, pengguna *model.Pengguna) error
	CariBerdasarkanEmail(ctx context.Context, email string) (*model.Pengguna, error)
}

type repositoriPenggunaMySQL struct {
	db *sql.DB
}

// BaruRepositoriPengguna membuat instance RepositoriPengguna berbasis MySQL.
func BaruRepositoriPengguna(db *sql.DB) RepositoriPengguna {
	return &repositoriPenggunaMySQL{db: db}
}

// Buat menyimpan data pengguna baru dan mengisi ID serta DibuatPada dari database.
func (r *repositoriPenggunaMySQL) Buat(ctx context.Context, pengguna *model.Pengguna) error {
	const queryTambah = `INSERT INTO users (name, email, password) VALUES (?, ?, ?)`

	hasil, err := r.db.ExecContext(ctx, queryTambah, pengguna.Nama, pengguna.Email, pengguna.Password)
	if err != nil {
		if adalahKodeErrorMySQL(err, kodeMySQLDuplikat) {
			return fmt.Errorf("%w: %v", ErrDuplikat, err)
		}
		return fmt.Errorf("gagal menambah pengguna: %w", err)
	}

	id, err := hasil.LastInsertId()
	if err != nil {
		return fmt.Errorf("gagal mengambil id pengguna baru: %w", err)
	}
	pengguna.ID = id

	const queryWaktu = `SELECT created_at FROM users WHERE id = ?`
	if err := r.db.QueryRowContext(ctx, queryWaktu, id).Scan(&pengguna.DibuatPada); err != nil {
		return fmt.Errorf("gagal mengambil waktu dibuat pengguna: %w", err)
	}

	return nil
}

// CariBerdasarkanEmail mengambil data pengguna berdasarkan email atau mengembalikan ErrTidakDitemukan.
func (r *repositoriPenggunaMySQL) CariBerdasarkanEmail(ctx context.Context, email string) (*model.Pengguna, error) {
	const query = `
		SELECT id, name, email, password, created_at
		FROM users
		WHERE email = ?
		LIMIT 1
	`

	var pengguna model.Pengguna
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&pengguna.ID,
		&pengguna.Nama,
		&pengguna.Email,
		&pengguna.Password,
		&pengguna.DibuatPada,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTidakDitemukan
		}
		return nil, fmt.Errorf("gagal mencari pengguna berdasarkan email: %w", err)
	}

	return &pengguna, nil
}
