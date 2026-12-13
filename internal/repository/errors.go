package repository

import (
	"errors"

	"github.com/go-sql-driver/mysql"
)

const (
	kodeMySQLDuplikat           uint16 = 1062
	kodeMySQLForeignKeyDipakai  uint16 = 1451
	kodeMySQLForeignKeyIndukAda uint16 = 1452
)

var (
	// ErrTidakDitemukan menandakan data yang diminta tidak ada di database.
	ErrTidakDitemukan = errors.New("data tidak ditemukan")
	// ErrDuplikat menandakan pelanggaran constraint unik (unique key).
	ErrDuplikat = errors.New("data duplikat")
	// ErrRelasiForeignKey menandakan pelanggaran constraint foreign key.
	ErrRelasiForeignKey = errors.New("pelanggaran relasi foreign key")
)

func adalahKodeErrorMySQL(err error, kode uint16) bool {
	var errMySQL *mysql.MySQLError
	return errors.As(err, &errMySQL) && errMySQL.Number == kode
}
