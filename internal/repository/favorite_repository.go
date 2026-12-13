package repository

import (
	"context"
	"database/sql"
	"fmt"

	"resepku/internal/model"
)

// RepositoriFavorit mendefinisikan operasi database untuk daftar resep favorit pengguna.
type RepositoriFavorit interface {
	AmbilBerdasarkanIDPengguna(ctx context.Context, idPengguna int64) ([]model.Resep, error)
	Buat(ctx context.Context, favorit *model.Favorit) error
	Hapus(ctx context.Context, idPengguna int64, idResep int64) error
}

type repositoriFavoritMySQL struct {
	db *sql.DB
}

// BaruRepositoriFavorit membuat instance RepositoriFavorit berbasis MySQL.
func BaruRepositoriFavorit(db *sql.DB) RepositoriFavorit {
	return &repositoriFavoritMySQL{db: db}
}

// AmbilBerdasarkanIDPengguna mengambil daftar resep yang difavoritkan pengguna.
func (r *repositoriFavoritMySQL) AmbilBerdasarkanIDPengguna(ctx context.Context, idPengguna int64) ([]model.Resep, error) {
	const query = `
		SELECT r.id, r.user_id, r.category_id, r.title, r.description, r.servings, r.cook_time, r.created_at, r.updated_at
		FROM favorites f
		INNER JOIN recipes r ON r.id = f.recipe_id
		WHERE f.user_id = ?
		ORDER BY r.id DESC
	`

	baris, err := r.db.QueryContext(ctx, query, idPengguna)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar resep favorit: %w", err)
	}
	defer baris.Close()

	daftarResep := make([]model.Resep, 0)
	for baris.Next() {
		resep, err := pindaiBarisResep(baris)
		if err != nil {
			return nil, fmt.Errorf("gagal membaca baris resep favorit: %w", err)
		}
		daftarResep = append(daftarResep, *resep)
	}

	if err := baris.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca hasil query resep favorit: %w", err)
	}

	return daftarResep, nil
}

// Buat menyimpan relasi resep favorit pengguna dan memetakan duplikasi/FK ke error domain.
func (r *repositoriFavoritMySQL) Buat(ctx context.Context, favorit *model.Favorit) error {
	const queryTambah = `
		INSERT INTO favorites (user_id, recipe_id)
		VALUES (?, ?)
	`

	if _, err := r.db.ExecContext(ctx, queryTambah, favorit.IDPengguna, favorit.IDResep); err != nil {
		if adalahKodeErrorMySQL(err, kodeMySQLDuplikat) {
			return fmt.Errorf("%w: %v", ErrDuplikat, err)
		}
		if adalahKodeErrorMySQL(err, kodeMySQLForeignKeyIndukAda) {
			return fmt.Errorf("%w: %v", ErrRelasiForeignKey, err)
		}
		return fmt.Errorf("gagal menambahkan favorit: %w", err)
	}

	return nil
}

// Hapus menghapus resep dari daftar favorit pengguna atau mengembalikan ErrTidakDitemukan.
func (r *repositoriFavoritMySQL) Hapus(ctx context.Context, idPengguna int64, idResep int64) error {
	const queryHapus = `
		DELETE FROM favorites
		WHERE user_id = ? AND recipe_id = ?
	`

	hasil, err := r.db.ExecContext(ctx, queryHapus, idPengguna, idResep)
	if err != nil {
		return fmt.Errorf("gagal menghapus favorit: %w", err)
	}

	barisTerpengaruh, err := hasil.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa jumlah baris favorit yang dihapus: %w", err)
	}
	if barisTerpengaruh == 0 {
		return ErrTidakDitemukan
	}

	return nil
}
