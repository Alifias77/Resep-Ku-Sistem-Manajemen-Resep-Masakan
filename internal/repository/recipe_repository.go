package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"resepku/internal/model"
)

// RepositoriResep mendefinisikan operasi database untuk entitas resep masakan.
type RepositoriResep interface {
	AmbilSemua(ctx context.Context, filter model.FilterResep) ([]model.Resep, int64, error)
	AmbilBerdasarkanID(ctx context.Context, id int64) (*model.Resep, error)
	Buat(ctx context.Context, resep *model.Resep) error
	Perbarui(ctx context.Context, resep *model.Resep) error
	Hapus(ctx context.Context, id int64) error
}

type repositoriResepMySQL struct {
	db *sql.DB
}

// BaruRepositoriResep membuat instance RepositoriResep berbasis MySQL.
func BaruRepositoriResep(db *sql.DB) RepositoriResep {
	return &repositoriResepMySQL{db: db}
}

// AmbilSemua mengambil daftar resep dengan filter opsional category_id dan paginasi.
func (r *repositoriResepMySQL) AmbilSemua(ctx context.Context, filter model.FilterResep) ([]model.Resep, int64, error) {
	halaman := filter.Halaman
	if halaman < 1 {
		halaman = 1
	}
	batas := filter.Batas
	if batas < 1 {
		batas = 10
	}

	klausaWhere := ""
	var argumenFilter []any
	if filter.IDKategori != nil {
		klausaWhere = " WHERE category_id = ?"
		argumenFilter = append(argumenFilter, *filter.IDKategori)
	}

	queryTotal := "SELECT COUNT(*) FROM recipes" + klausaWhere
	var total int64
	if err := r.db.QueryRowContext(ctx, queryTotal, argumenFilter...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total resep: %w", err)
	}

	offset := (halaman - 1) * batas
	queryDaftar := `
		SELECT id, user_id, category_id, title, description, servings, cook_time, created_at, updated_at
		FROM recipes` + klausaWhere + `
		ORDER BY id DESC
		LIMIT ? OFFSET ?
	`

	argumenDaftar := append([]any{}, argumenFilter...)
	argumenDaftar = append(argumenDaftar, batas, offset)

	baris, err := r.db.QueryContext(ctx, queryDaftar, argumenDaftar...)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar resep: %w", err)
	}
	defer baris.Close()

	daftarResep := make([]model.Resep, 0)
	for baris.Next() {
		resep, err := pindaiBarisResep(baris)
		if err != nil {
			return nil, 0, fmt.Errorf("gagal membaca baris resep: %w", err)
		}
		daftarResep = append(daftarResep, *resep)
	}

	if err := baris.Err(); err != nil {
		return nil, 0, fmt.Errorf("gagal membaca hasil query resep: %w", err)
	}

	return daftarResep, total, nil
}

// AmbilBerdasarkanID mengambil satu resep berdasarkan ID atau mengembalikan ErrTidakDitemukan.
func (r *repositoriResepMySQL) AmbilBerdasarkanID(ctx context.Context, id int64) (*model.Resep, error) {
	const query = `
		SELECT id, user_id, category_id, title, description, servings, cook_time, created_at, updated_at
		FROM recipes
		WHERE id = ?
		LIMIT 1
	`

	row := r.db.QueryRowContext(ctx, query, id)
	resep, err := pindaiBarisResep(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTidakDitemukan
		}
		return nil, fmt.Errorf("gagal mencari resep berdasarkan id: %w", err)
	}

	return resep, nil
}

// Buat menyimpan resep baru dan mengisi ID serta timestamp dari database.
func (r *repositoriResepMySQL) Buat(ctx context.Context, resep *model.Resep) error {
	const queryTambah = `
		INSERT INTO recipes (user_id, category_id, title, description, servings, cook_time)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	hasil, err := r.db.ExecContext(
		ctx,
		queryTambah,
		resep.IDPengguna,
		resep.IDKategori,
		resep.Judul,
		resep.Deskripsi,
		resep.Porsi,
		resep.LamaMasak,
	)
	if err != nil {
		if adalahKodeErrorMySQL(err, kodeMySQLForeignKeyIndukAda) {
			return fmt.Errorf("%w: %v", ErrRelasiForeignKey, err)
		}
		return fmt.Errorf("gagal menambah resep: %w", err)
	}

	id, err := hasil.LastInsertId()
	if err != nil {
		return fmt.Errorf("gagal mengambil id resep baru: %w", err)
	}

	tersimpan, err := r.AmbilBerdasarkanID(ctx, id)
	if err != nil {
		return fmt.Errorf("gagal mengambil data resep baru: %w", err)
	}
	*resep = *tersimpan

	return nil
}

// Perbarui mengubah data resep beserta updated_at lalu menyegarkan datanya dari database.
func (r *repositoriResepMySQL) Perbarui(ctx context.Context, resep *model.Resep) error {
	const queryUbah = `
		UPDATE recipes
		SET category_id = ?, title = ?, description = ?, servings = ?, cook_time = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	if _, err := r.db.ExecContext(
		ctx,
		queryUbah,
		resep.IDKategori,
		resep.Judul,
		resep.Deskripsi,
		resep.Porsi,
		resep.LamaMasak,
		resep.ID,
	); err != nil {
		if adalahKodeErrorMySQL(err, kodeMySQLForeignKeyIndukAda) {
			return fmt.Errorf("%w: %v", ErrRelasiForeignKey, err)
		}
		return fmt.Errorf("gagal memperbarui resep: %w", err)
	}

	terbaru, err := r.AmbilBerdasarkanID(ctx, resep.ID)
	if err != nil {
		return err
	}
	*resep = *terbaru

	return nil
}

// Hapus menghapus resep berdasarkan ID atau mengembalikan ErrTidakDitemukan.
func (r *repositoriResepMySQL) Hapus(ctx context.Context, id int64) error {
	const queryHapus = `DELETE FROM recipes WHERE id = ?`

	hasil, err := r.db.ExecContext(ctx, queryHapus, id)
	if err != nil {
		return fmt.Errorf("gagal menghapus resep: %w", err)
	}

	barisTerpengaruh, err := hasil.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa jumlah baris resep yang dihapus: %w", err)
	}
	if barisTerpengaruh == 0 {
		return ErrTidakDitemukan
	}

	return nil
}

type pemindaiBaris interface {
	Scan(dest ...any) error
}

func pindaiBarisResep(pemindai pemindaiBaris) (*model.Resep, error) {
	var resep model.Resep
	var deskripsi sql.NullString

	if err := pemindai.Scan(
		&resep.ID,
		&resep.IDPengguna,
		&resep.IDKategori,
		&resep.Judul,
		&deskripsi,
		&resep.Porsi,
		&resep.LamaMasak,
		&resep.DibuatPada,
		&resep.DiubahPada,
	); err != nil {
		return nil, err
	}

	resep.Deskripsi = deskripsi.String
	return &resep, nil
}
