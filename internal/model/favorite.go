package model

// Favorit merepresentasikan entitas relasi resep favorit pengguna di database.
type Favorit struct {
	IDPengguna int64 `json:"user_id"`
	IDResep    int64 `json:"recipe_id"`
}
