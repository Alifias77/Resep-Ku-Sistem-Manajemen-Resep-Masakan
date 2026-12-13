package model

// Bahan merepresentasikan entitas bahan makanan dalam suatu resep di database.
type Bahan struct {
	ID      int64   `json:"id"`
	IDResep int64   `json:"recipe_id"`
	Nama    string  `json:"name"`
	Jumlah  float64 `json:"quantity"`
	Satuan  string  `json:"unit"`
}

// PermintaanBahan merepresentasikan payload JSON untuk membuat atau memperbarui bahan.
type PermintaanBahan struct {
	Nama   string  `json:"name"`
	Jumlah float64 `json:"quantity"`
	Satuan string  `json:"unit"`
}

// PermintaanBuatBahan merepresentasikan payload JSON untuk POST /api/v1/recipes/{id}/ingredients.
type PermintaanBuatBahan = PermintaanBahan

// PermintaanPerbaruiBahan merepresentasikan payload JSON untuk PUT /api/v1/ingredients/{id}.
type PermintaanPerbaruiBahan = PermintaanBahan
