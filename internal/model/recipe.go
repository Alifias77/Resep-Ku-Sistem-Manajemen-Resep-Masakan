package model

import "time"

// Resep merepresentasikan entitas resep masakan di database.
type Resep struct {
	ID         int64     `json:"id"`
	IDPengguna int64     `json:"user_id"`
	IDKategori int64     `json:"category_id"`
	Judul      string    `json:"title"`
	Deskripsi  string    `json:"description"`
	Porsi      int       `json:"servings"`
	LamaMasak  int       `json:"cook_time"`
	DibuatPada time.Time `json:"created_at"`
	DiubahPada time.Time `json:"updated_at"`
}

// PermintaanResep merepresentasikan payload JSON untuk membuat atau memperbarui resep.
type PermintaanResep struct {
	IDKategori int64  `json:"category_id"`
	Judul      string `json:"title"`
	Deskripsi  string `json:"description"`
	Porsi      int    `json:"servings"`
	LamaMasak  *int   `json:"cook_time"`
}

// PermintaanBuatResep merepresentasikan payload JSON untuk POST /api/v1/recipes.
type PermintaanBuatResep = PermintaanResep

// PermintaanPerbaruiResep merepresentasikan payload JSON untuk PUT /api/v1/recipes/{id}.
type PermintaanPerbaruiResep = PermintaanResep

// FilterResep menyimpan parameter filter dan paginasi untuk daftar resep.
type FilterResep struct {
	IDKategori *int64
	Halaman    int
	Batas      int
}

// InfoPaginasi merepresentasikan metadata paginasi pada respons daftar data.
type InfoPaginasi struct {
	Halaman      int   `json:"page"`
	Batas        int   `json:"limit"`
	TotalData    int64 `json:"total"`
	TotalHalaman int   `json:"total_pages"`
}

// ResponsDaftarResep merepresentasikan data respons untuk GET /api/v1/recipes.
type ResponsDaftarResep struct {
	DaftarResep []Resep      `json:"recipes"`
	Paginasi    InfoPaginasi `json:"pagination"`
}

// DetailResep merepresentasikan respons detail resep gabungan beserta daftar bahan dan langkah memasak.
type DetailResep struct {
	Resep
	DaftarBahan   []Bahan   `json:"ingredients"`
	DaftarLangkah []Langkah `json:"steps"`
}
