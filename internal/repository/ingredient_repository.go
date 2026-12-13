package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"resepku/internal/model"
)

// RepositoriBahan mendefinisikan operasi database untuk bahan makanan dalam resep.
type RepositoriBahan interface {
	AmbilBerdasarkanIDResep(ctx context.Context, idResep int64) ([]model.Bahan, error)
	AmbilBerdasarkanID(ctx context.Context, id int64) (*model.Bahan, error)
	Buat(ctx context.Context, bahan *model.Bahan) error
	Perbarui(ctx context.Context, bahan *model.Bahan) error
	Hapus(ctx context.Context, id int64) error
}

type repositoriBahanMySQL struct {
	db *sql.DB
}

// BaruRepositoriBahan membuat instance RepositoriBahan berbasis MySQL.
func BaruRepositoriBahan(db *sql.DB) RepositoriBahan {
	return &repositoriBahanMySQL{db: db}
}

// AmbilBerdasarkanIDResep mengambil seluruh bahan untuk suatu resep berurutan berdasarkan ID menaik.
func (r *repositoriBahanMySQL) AmbilBerdasarkanIDResep(ctx context.Context, idResep int64) ([]model.Bahan, error) {
	const query = `
		SELECT id, recipe_id, name, quantity, unit
		FROM ingredients
		WHERE recipe_id = ?
		ORDER BY id ASC
	`

	baris, err := r.db.QueryContext(ctx, query, idResep)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar bahan resep: %w", err)
	}
	defer baris.Close()

	daftarBahan := make([]model.Bahan, 0)
	for baris.Next() {
		bahan, err := pindaiBarisBahan(baris)
		if err != nil {
			return nil, fmt.Errorf("gagal membaca baris bahan: %w", err)
		}
		daftarBahan = append(daftarBahan, *bahan)
	}

	if err := baris.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca hasil query bahan: %w", err)
	}

	return daftarBahan, nil
}

// AmbilBerdasarkanID mengambil satu bahan berdasarkan ID atau mengembalikan ErrTidakDitemukan.
func (r *repositoriBahanMySQL) AmbilBerdasarkanID(ctx context.Context, id int64) (*model.Bahan, error) {
	const query = `
		SELECT id, recipe_id, name, quantity, unit
		FROM ingredients
		WHERE id = ?
		LIMIT 1
	`

	row := r.db.QueryRowContext(ctx, query, id)
	bahan, err := pindaiBarisBahan(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTidakDitemukan
		}
		return nil, fmt.Errorf("gagal mencari bahan berdasarkan id: %w", err)
	}

	return bahan, nil
}

// Buat menyimpan bahan baru untuk suatu resep dan mengisi ID hasil database.
func (r *repositoriBahanMySQL) Buat(ctx context.Context, bahan *model.Bahan) error {
	const queryTambah = `
		INSERT INTO ingredients (recipe_id, name, quantity, unit)
		VALUES (?, ?, ?, ?)
	`

	hasil, err := r.db.ExecContext(ctx, queryTambah, bahan.IDResep, bahan.Nama, bahan.Jumlah, bahan.Satuan)
	if err != nil {
		if adalahKodeErrorMySQL(err, kodeMySQLForeignKeyIndukAda) {
			return fmt.Errorf("%w: %v", ErrRelasiForeignKey, err)
		}
		return fmt.Errorf("gagal menambah bahan: %w", err)
	}

	id, err := hasil.LastInsertId()
	if err != nil {
		return fmt.Errorf("gagal mengambil id bahan baru: %w", err)
	}

	tersimpan, err := r.AmbilBerdasarkanID(ctx, id)
	if err != nil {
		return fmt.Errorf("gagal mengambil data bahan baru: %w", err)
	}
	*bahan = *tersimpan

	return nil
}

// Perbarui mengubah data bahan lalu menyegarkan datanya dari database.
func (r *repositoriBahanMySQL) Perbarui(ctx context.Context, bahan *model.Bahan) error {
	const queryUbah = `
		UPDATE ingredients
		SET name = ?, quantity = ?, unit = ?
		WHERE id = ?
	`

	if _, err := r.db.ExecContext(ctx, queryUbah, bahan.Nama, bahan.Jumlah, bahan.Satuan, bahan.ID); err != nil {
		return fmt.Errorf("gagal memperbarui bahan: %w", err)
	}

	terbaru, err := r.AmbilBerdasarkanID(ctx, bahan.ID)
	if err != nil {
		return err
	}
	*bahan = *terbaru

	return nil
}

// Hapus menghapus bahan berdasarkan ID atau mengembalikan ErrTidakDitemukan.
func (r *repositoriBahanMySQL) Hapus(ctx context.Context, id int64) error {
	const queryHapus = `DELETE FROM ingredients WHERE id = ?`
	return hapusBerdasarkanID(ctx, r.db, queryHapus, id, "bahan")
}

func pindaiBarisBahan(pemindai pemindaiBaris) (*model.Bahan, error) {
	var bahan model.Bahan
	if err := pemindai.Scan(
		&bahan.ID,
		&bahan.IDResep,
		&bahan.Nama,
		&bahan.Jumlah,
		&bahan.Satuan,
	); err != nil {
		return nil, err
	}
	return &bahan, nil
}
