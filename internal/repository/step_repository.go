package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"resepku/internal/model"
)

// RepositoriLangkah mendefinisikan operasi database untuk langkah memasak dalam resep.
type RepositoriLangkah interface {
	AmbilBerdasarkanIDResep(ctx context.Context, idResep int64) ([]model.Langkah, error)
	AmbilBerdasarkanID(ctx context.Context, id int64) (*model.Langkah, error)
	Buat(ctx context.Context, langkah *model.Langkah) error
	Perbarui(ctx context.Context, langkah *model.Langkah) error
	Hapus(ctx context.Context, id int64) error
}

type repositoriLangkahMySQL struct {
	db *sql.DB
}

// BaruRepositoriLangkah membuat instance RepositoriLangkah berbasis MySQL.
func BaruRepositoriLangkah(db *sql.DB) RepositoriLangkah {
	return &repositoriLangkahMySQL{db: db}
}

// AmbilBerdasarkanIDResep mengambil seluruh langkah untuk suatu resep berurutan berdasarkan step_number menaik.
func (r *repositoriLangkahMySQL) AmbilBerdasarkanIDResep(ctx context.Context, idResep int64) ([]model.Langkah, error) {
	const query = `
		SELECT id, recipe_id, step_number, instruction
		FROM steps
		WHERE recipe_id = ?
		ORDER BY step_number ASC, id ASC
	`

	baris, err := r.db.QueryContext(ctx, query, idResep)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar langkah resep: %w", err)
	}
	defer baris.Close()

	daftarLangkah := make([]model.Langkah, 0)
	for baris.Next() {
		langkah, err := pindaiBarisLangkah(baris)
		if err != nil {
			return nil, fmt.Errorf("gagal membaca baris langkah: %w", err)
		}
		daftarLangkah = append(daftarLangkah, *langkah)
	}

	if err := baris.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca hasil query langkah: %w", err)
	}

	return daftarLangkah, nil
}

// AmbilBerdasarkanID mengambil satu langkah berdasarkan ID atau mengembalikan ErrTidakDitemukan.
func (r *repositoriLangkahMySQL) AmbilBerdasarkanID(ctx context.Context, id int64) (*model.Langkah, error) {
	const query = `
		SELECT id, recipe_id, step_number, instruction
		FROM steps
		WHERE id = ?
		LIMIT 1
	`

	row := r.db.QueryRowContext(ctx, query, id)
	langkah, err := pindaiBarisLangkah(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTidakDitemukan
		}
		return nil, fmt.Errorf("gagal mencari langkah berdasarkan id: %w", err)
	}

	return langkah, nil
}

// Buat menyimpan langkah memasak baru untuk suatu resep dan memetakan duplikasi step_number ke ErrDuplikat.
func (r *repositoriLangkahMySQL) Buat(ctx context.Context, langkah *model.Langkah) error {
	const queryTambah = `
		INSERT INTO steps (recipe_id, step_number, instruction)
		VALUES (?, ?, ?)
	`

	hasil, err := r.db.ExecContext(ctx, queryTambah, langkah.IDResep, langkah.NomorLangkah, langkah.Instruksi)
	if err != nil {
		if adalahKodeErrorMySQL(err, kodeMySQLDuplikat) {
			return fmt.Errorf("%w: %v", ErrDuplikat, err)
		}
		if adalahKodeErrorMySQL(err, kodeMySQLForeignKeyIndukAda) {
			return fmt.Errorf("%w: %v", ErrRelasiForeignKey, err)
		}
		return fmt.Errorf("gagal menambah langkah: %w", err)
	}

	id, err := hasil.LastInsertId()
	if err != nil {
		return fmt.Errorf("gagal mengambil id langkah baru: %w", err)
	}

	tersimpan, err := r.AmbilBerdasarkanID(ctx, id)
	if err != nil {
		return fmt.Errorf("gagal mengambil data langkah baru: %w", err)
	}
	*langkah = *tersimpan

	return nil
}

// Perbarui mengubah data langkah dan memetakan duplikasi step_number ke ErrDuplikat.
func (r *repositoriLangkahMySQL) Perbarui(ctx context.Context, langkah *model.Langkah) error {
	const queryUbah = `
		UPDATE steps
		SET step_number = ?, instruction = ?
		WHERE id = ?
	`

	if _, err := r.db.ExecContext(ctx, queryUbah, langkah.NomorLangkah, langkah.Instruksi, langkah.ID); err != nil {
		if adalahKodeErrorMySQL(err, kodeMySQLDuplikat) {
			return fmt.Errorf("%w: %v", ErrDuplikat, err)
		}
		return fmt.Errorf("gagal memperbarui langkah: %w", err)
	}

	terbaru, err := r.AmbilBerdasarkanID(ctx, langkah.ID)
	if err != nil {
		return err
	}
	*langkah = *terbaru

	return nil
}

// Hapus menghapus langkah berdasarkan ID atau mengembalikan ErrTidakDitemukan.
func (r *repositoriLangkahMySQL) Hapus(ctx context.Context, id int64) error {
	const queryHapus = `DELETE FROM steps WHERE id = ?`
	return hapusBerdasarkanID(ctx, r.db, queryHapus, id, "langkah")
}

func pindaiBarisLangkah(pemindai pemindaiBaris) (*model.Langkah, error) {
	var langkah model.Langkah
	if err := pemindai.Scan(
		&langkah.ID,
		&langkah.IDResep,
		&langkah.NomorLangkah,
		&langkah.Instruksi,
	); err != nil {
		return nil, err
	}
	return &langkah, nil
}
