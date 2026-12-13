package model

import "time"

// Kategori merepresentasikan entitas kategori resep di database.
type Kategori struct {
	ID         int64     `json:"id"`
	Nama       string    `json:"name"`
	DibuatPada time.Time `json:"created_at"`
}

// PermintaanBuatKategori merepresentasikan payload JSON untuk POST /api/v1/categories.
type PermintaanBuatKategori struct {
	Nama string `json:"name"`
}

// PermintaanPerbaruiKategori merepresentasikan payload JSON untuk PUT /api/v1/categories/{id}.
type PermintaanPerbaruiKategori struct {
	Nama string `json:"name"`
}
