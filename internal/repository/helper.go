package repository

import (
	"context"
	"database/sql"
	"fmt"
)

func hapusBerdasarkanID(ctx context.Context, db *sql.DB, query string, id int64, namaEntitas string) error {
	hasil, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("gagal menghapus %s: %w", namaEntitas, err)
	}

	barisTerpengaruh, err := hasil.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa jumlah baris %s yang dihapus: %w", namaEntitas, err)
	}
	if barisTerpengaruh == 0 {
		return ErrTidakDitemukan
	}

	return nil
}
