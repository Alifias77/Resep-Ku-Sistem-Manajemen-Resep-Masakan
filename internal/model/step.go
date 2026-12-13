package model

// Langkah merepresentasikan entitas langkah memasak dalam suatu resep di database.
type Langkah struct {
	ID           int64  `json:"id"`
	IDResep      int64  `json:"recipe_id"`
	NomorLangkah int    `json:"step_number"`
	Instruksi    string `json:"instruction"`
}

// PermintaanLangkah merepresentasikan payload JSON untuk membuat atau memperbarui langkah memasak.
type PermintaanLangkah struct {
	NomorLangkah int    `json:"step_number"`
	Instruksi    string `json:"instruction"`
}

// PermintaanBuatLangkah merepresentasikan payload JSON untuk POST /api/v1/recipes/{id}/steps.
type PermintaanBuatLangkah = PermintaanLangkah

// PermintaanPerbaruiLangkah merepresentasikan payload JSON untuk PUT /api/v1/steps/{id}.
type PermintaanPerbaruiLangkah = PermintaanLangkah
