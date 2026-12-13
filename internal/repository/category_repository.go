package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"resepku/internal/model"
)

// RepositoriKategori mendefinisikan operasi database untuk kategori resep.
type RepositoriKategori interface {
	AmbilSemua(ctx context.Context) ([]model.Kategori, error)
	AmbilBerdasarkanID(ctx context.Context, id int64) (*model.Kategori, error)
	Buat(ctx context.Context, kategori *model.Kategori) error
	Perbarui(ctx context.Context, kategori *model.Kategori) error
	Hapus(ctx context.Context, id int64) error
}

type repositoriKategoriMySQL struct {
	db *sql.DB
}

// BaruRepositoriKategori membuat instance RepositoriKategori berbasis MySQL.
func BaruRepositoriKategori(db *sql.DB) RepositoriKategori {
	return &repositoriKategoriMySQL{db: db}
}

// AmbilSemua mengambil seluruh daftar kategori berurutan berdasarkan ID menaik.
func (r *repositoriKategoriMySQL) AmbilSemua(ctx context.Context) ([]model.Kategori, error) {
	const query = `
		SELECT id, name, created_at
		FROM categories
		ORDER BY id ASC
	`

	baris, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar kategori: %w", err)
	}
	defer baris.Close()

	daftarKategori := make([]model.Kategori, 0)
	for baris.Next() {
		var kategori model.Kategori
		if err := baris.Scan(&kategori.ID, &kategori.Nama, &kategori.DibuatPada); err != nil {
			return nil, fmt.Errorf("gagal membaca baris kategori: %w", err)
		}
		daftarKategori = append(daftarKategori, kategori)
	}

	if err := baris.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca hasil query kategori: %w", err)
	}

	return daftarKategori, nil
}

// AmbilBerdasarkanID mengambil satu kategori berdasarkan ID atau mengembalikan ErrTidakDitemukan.
func (r *repositoriKategoriMySQL) AmbilBerdasarkanID(ctx context.Context, id int64) (*model.Kategori, error) {
	const query = `
		SELECT id, name, created_at
		FROM categories
		WHERE id = ?
		LIMIT 1
	`

	var kategori model.Kategori
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&kategori.ID,
		&kategori.Nama,
		&kategori.DibuatPada,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTidakDitemukan
		}
		return nil, fmt.Errorf("gagal mencari kategori berdasarkan id: %w", err)
	}

	return &kategori, nil
}

// Buat menyimpan kategori baru dan mengisi ID serta DibuatPada dari database.
func (r *repositoriKategoriMySQL) Buat(ctx context.Context, kategori *model.Kategori) error {
	const queryTambah = `INSERT INTO categories (name) VALUES (?)`

	hasil, err := r.db.ExecContext(ctx, queryTambah, kategori.Nama)
	if err != nil {
		if adalahKodeErrorMySQL(err, kodeMySQLDuplikat) {
			return fmt.Errorf("%w: %v", ErrDuplikat, err)
		}
		return fmt.Errorf("gagal menambah kategori: %w", err)
	}

	id, err := hasil.LastInsertId()
	if err != nil {
		return fmt.Errorf("gagal mengambil id kategori baru: %w", err)
	}
	kategori.ID = id

	const queryWaktu = `SELECT created_at FROM categories WHERE id = ?`
	if err := r.db.QueryRowContext(ctx, queryWaktu, id).Scan(&kategori.DibuatPada); err != nil {
		return fmt.Errorf("gagal mengambil waktu dibuat kategori: %w", err)
	}

	return nil
}

// Perbarui mengubah nama kategori dan menyegarkan datanya dari database.
func (r *repositoriKategoriMySQL) Perbarui(ctx context.Context, kategori *model.Kategori) error {
	const queryUbah = `UPDATE categories SET name = ? WHERE id = ?`

	if _, err := r.db.ExecContext(ctx, queryUbah, kategori.Nama, kategori.ID); err != nil {
		if adalahKodeErrorMySQL(err, kodeMySQLDuplikat) {
			return fmt.Errorf("%w: %v", ErrDuplikat, err)
		}
		return fmt.Errorf("gagal memperbarui kategori: %w", err)
	}

	terbaru, err := r.AmbilBerdasarkanID(ctx, kategori.ID)
	if err != nil {
		return err
	}
	*kategori = *terbaru

	return nil
}

// Hapus menghapus kategori berdasarkan ID dan memetakan error tidak ada / relasi FK.
func (r *repositoriKategoriMySQL) Hapus(ctx context.Context, id int64) error {
	const queryHapus = `DELETE FROM categories WHERE id = ?`

	hasil, err := r.db.ExecContext(ctx, queryHapus, id)
	if err != nil {
		if adalahKodeErrorMySQL(err, kodeMySQLForeignKeyDipakai) {
			return fmt.Errorf("%w: %v", ErrRelasiForeignKey, err)
		}
		return fmt.Errorf("gagal menghapus kategori: %w", err)
	}

	barisTerpengaruh, err := hasil.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa jumlah baris kategori yang dihapus: %w", err)
	}
	if barisTerpengaruh == 0 {
		return ErrTidakDitemukan
	}

	return nil
}
