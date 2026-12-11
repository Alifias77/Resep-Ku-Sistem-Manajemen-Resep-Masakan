# PRD: ResepKu (Sistem Manajemen Resep Masakan)

**Versi:** 1.0
**Tipe:** Backend REST API
**Bahasa:** Golang

---

## 1. Ringkasan

ResepKu adalah REST API untuk mengelola resep masakan. Pengguna dapat mendaftar, login, lalu membuat, melihat, mengubah, dan menghapus resep beserta kategori, bahan, dan langkah memasaknya. Proyek ini sengaja dibuat sederhana: fokus pada CRUD, autentikasi, struktur folder yang rapi, dan kode yang bersih.

## 2. Tujuan

- Membangun backend dengan arsitektur berlapis yang mudah dibaca.
- Menerapkan CRUD penuh pada semua entitas utama.
- Menerapkan autentikasi JWT dan proteksi endpoint.
- Minimal 5 tabel dengan relasi yang jelas.
- Seluruh endpoint dapat diuji lewat Bruno.

**Di luar cakupan (non-goals):** upload gambar, pencarian full-text, rating/komentar, frontend, deployment/CI-CD.

## 3. Tech Stack

| Komponen | Pilihan |
|---|---|
| Bahasa | Go 1.22+ |
| Router | `go-chi/chi` v5 |
| Database | PostgreSQL (alternatif: MySQL) |
| DB Driver | `jackc/pgx` atau `lib/pq` (MySQL: `go-sql-driver/mysql`) |
| Autentikasi | JWT (`golang-jwt/jwt` v5) |
| Hash password | `golang.org/x/crypto/bcrypt` |
| Konfigurasi | `.env` via `joho/godotenv` |
| Migrasi | File SQL manual (`migrations/`) |
| Testing API | Bruno |

Menggunakan `database/sql` standar (tanpa ORM) agar kode tetap sederhana dan mudah dipahami.

## 4. Kebutuhan Fungsional

### 4.1 Autentikasi
- Register dengan nama, email, dan password (password di-hash dengan bcrypt).
- Login mengembalikan token JWT (masa berlaku 24 jam).
- Semua endpoint selain register dan login wajib menyertakan header `Authorization: Bearer <token>`.

### 4.2 Kategori
- CRUD kategori (contoh: Sarapan, Dessert, Minuman).
- Nama kategori harus unik.

### 4.3 Resep
- CRUD resep: judul, deskripsi, porsi, lama memasak (menit), kategori.
- Resep dimiliki oleh user pembuatnya. Hanya pemilik yang boleh mengubah atau menghapus.
- Detail resep (`GET /recipes/{id}`) menampilkan sekaligus daftar bahan dan langkah.
- List resep mendukung filter `?category_id=` dan pagination `?page=&limit=`.

### 4.4 Bahan (Ingredients)
- CRUD bahan di dalam sebuah resep: nama, jumlah, satuan (contoh: Tepung, 250, gram).

### 4.5 Langkah (Steps)
- CRUD langkah memasak di dalam sebuah resep, berurutan berdasarkan `step_number`.

### 4.6 Favorit (Opsional / Bonus)
- User dapat menambah dan menghapus resep dari daftar favoritnya, serta melihat daftar favorit.

## 5. Aturan Bisnis (sesuai ketentuan tugas)

| Aturan | Pemenuhan |
|---|---|
| CRUD | Semua entitas punya Create, Read, Update, Delete |
| Has Authentication | JWT + middleware auth |
| Min. 5 tabel | users, categories, recipes, ingredients, steps (+ favorites) |
| Clean Code | Layering handler → service → repository, penamaan konsisten, error handling seragam |

## 6. Desain Database

```sql
CREATE TABLE users (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    email       VARCHAR(150) NOT NULL UNIQUE,
    password    VARCHAR(255) NOT NULL,
    created_at  TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE categories (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(100) NOT NULL UNIQUE,
    created_at  TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE recipes (
    id            SERIAL PRIMARY KEY,
    user_id       INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category_id   INT NOT NULL REFERENCES categories(id),
    title         VARCHAR(200) NOT NULL,
    description   TEXT,
    servings      INT NOT NULL DEFAULT 1,
    cook_time     INT NOT NULL DEFAULT 0, -- menit
    created_at    TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE ingredients (
    id          SERIAL PRIMARY KEY,
    recipe_id   INT NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
    name        VARCHAR(150) NOT NULL,
    quantity    NUMERIC(10,2) NOT NULL,
    unit        VARCHAR(30) NOT NULL
);

CREATE TABLE steps (
    id           SERIAL PRIMARY KEY,
    recipe_id    INT NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
    step_number  INT NOT NULL,
    instruction  TEXT NOT NULL,
    UNIQUE (recipe_id, step_number)
);

-- Opsional
CREATE TABLE favorites (
    user_id    INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    recipe_id  INT NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, recipe_id)
);
```

**Relasi:** `users 1—N recipes`, `categories 1—N recipes`, `recipes 1—N ingredients`, `recipes 1—N steps`, `users N—N recipes` (favorites).

## 7. Daftar Endpoint

Base URL: `http://localhost:8080/api/v1`

| Method | Endpoint | Auth | Deskripsi |
|---|---|---|---|
| POST | `/auth/register` | ❌ | Daftar akun |
| POST | `/auth/login` | ❌ | Login, dapat token |
| GET | `/categories` | ✅ | List kategori |
| GET | `/categories/{id}` | ✅ | Detail kategori |
| POST | `/categories` | ✅ | Buat kategori |
| PUT | `/categories/{id}` | ✅ | Ubah kategori |
| DELETE | `/categories/{id}` | ✅ | Hapus kategori |
| GET | `/recipes` | ✅ | List resep (filter + pagination) |
| GET | `/recipes/{id}` | ✅ | Detail resep + bahan + langkah |
| POST | `/recipes` | ✅ | Buat resep |
| PUT | `/recipes/{id}` | ✅ | Ubah resep (pemilik) |
| DELETE | `/recipes/{id}` | ✅ | Hapus resep (pemilik) |
| GET | `/recipes/{id}/ingredients` | ✅ | List bahan |
| POST | `/recipes/{id}/ingredients` | ✅ | Tambah bahan |
| PUT | `/ingredients/{id}` | ✅ | Ubah bahan |
| DELETE | `/ingredients/{id}` | ✅ | Hapus bahan |
| GET | `/recipes/{id}/steps` | ✅ | List langkah |
| POST | `/recipes/{id}/steps` | ✅ | Tambah langkah |
| PUT | `/steps/{id}` | ✅ | Ubah langkah |
| DELETE | `/steps/{id}` | ✅ | Hapus langkah |
| GET | `/favorites` | ✅ | List favorit saya (bonus) |
| POST | `/recipes/{id}/favorite` | ✅ | Tambah favorit (bonus) |
| DELETE | `/recipes/{id}/favorite` | ✅ | Hapus favorit (bonus) |

### Format Response Seragam

```json
// sukses
{ "success": true, "message": "recipe created", "data": { } }

// gagal
{ "success": false, "message": "validation error", "errors": ["title is required"] }
```

### Kode Status
`200` OK, `201` Created, `400` Bad Request, `401` Unauthorized, `403` Forbidden (bukan pemilik), `404` Not Found, `409` Conflict (email/kategori duplikat), `500` Internal Server Error.

### Contoh Payload

**POST /auth/register**
```json
{ "name": "Budi", "email": "budi@mail.com", "password": "rahasia123" }
```

**POST /recipes**
```json
{
  "category_id": 1,
  "title": "Nasi Goreng Sederhana",
  "description": "Nasi goreng bumbu dapur",
  "servings": 2,
  "cook_time": 15
}
```

## 8. Struktur Folder

```
resepku/
├── cmd/
│   └── api/
│       └── main.go              # entry point: load config, koneksi DB, jalankan server
├── internal/
│   ├── config/
│   │   └── config.go            # baca .env
│   ├── database/
│   │   └── postgres.go          # koneksi *sql.DB
│   ├── model/                   # struct entitas & request/response
│   │   ├── user.go
│   │   ├── category.go
│   │   ├── recipe.go
│   │   ├── ingredient.go
│   │   └── step.go
│   ├── repository/              # akses DB (query SQL)
│   │   ├── user_repository.go
│   │   ├── category_repository.go
│   │   ├── recipe_repository.go
│   │   ├── ingredient_repository.go
│   │   └── step_repository.go
│   ├── service/                 # logika bisnis & validasi
│   │   ├── auth_service.go
│   │   ├── category_service.go
│   │   ├── recipe_service.go
│   │   ├── ingredient_service.go
│   │   └── step_service.go
│   ├── handler/                 # HTTP handler (parse request, panggil service)
│   │   ├── auth_handler.go
│   │   ├── category_handler.go
│   │   ├── recipe_handler.go
│   │   ├── ingredient_handler.go
│   │   └── step_handler.go
│   ├── middleware/
│   │   └── auth.go              # validasi JWT, simpan user_id di context
│   ├── router/
│   │   └── router.go            # definisi route chi
│   └── response/
│       └── response.go          # helper JSON sukses/error
├── migrations/
│   ├── 001_create_users.sql
│   ├── 002_create_categories.sql
│   ├── 003_create_recipes.sql
│   ├── 004_create_ingredients.sql
│   └── 005_create_steps.sql
├── bruno/                       # koleksi Bruno
│   ├── bruno.json
│   ├── environments/
│   │   └── local.bru
│   ├── auth/
│   ├── categories/
│   ├── recipes/
│   ├── ingredients/
│   └── steps/
├── .env.example
├── .gitignore
├── go.mod
└── README.md
```

**Alur satu request:** `router` → `middleware (JWT)` → `handler` → `service` → `repository` → DB. Setiap lapisan hanya memanggil lapisan di bawahnya.

## 9. Pengujian dengan Bruno

- Koleksi disimpan di folder `bruno/` agar ikut di-commit.
- Environment `local` berisi `baseUrl = http://localhost:8080/api/v1` dan variabel `token`.
- Request **Login** memakai script post-response untuk menyimpan token otomatis:
  ```js
  bru.setEnvVar("token", res.body.data.token);
  ```
- Request lain memakai auth *Bearer Token* dengan nilai `{{token}}`.
- Urutan uji: Register → Login → Create Category → Create Recipe → Add Ingredient → Add Step → Get Recipe Detail → Update → Delete.
- Tambahkan assertion dasar di Bruno (status code, `success == true`).
- Skenario negatif: tanpa token (401), mengubah resep milik orang lain (403), data tidak valid (400), ID tidak ada (404).

## 10. Kebutuhan Non-Fungsional

- Password tidak pernah dikembalikan di response.
- Query memakai parameter (`$1, $2`) untuk mencegah SQL injection.
- Secret JWT dan kredensial DB hanya dari environment variable.
- Error internal tidak membocorkan detail ke client; dicatat lewat log.
- Server berjalan di port `8080` (configurable).

## 11. Rencana Pengerjaan

| Tahap | Pekerjaan |
|---|---|
| 1 | Setup proyek, `go.mod`, config, koneksi DB, migrasi |
| 2 | Auth: register, login, middleware JWT |
| 3 | CRUD categories |
| 4 | CRUD recipes (termasuk cek kepemilikan, pagination) |
| 5 | CRUD ingredients dan steps |
| 6 | Detail resep gabungan, favorites (bonus) |
| 7 | Koleksi Bruno, README, rapikan kode |

## 12. Kriteria Penerimaan

- [ ] Server jalan dan terhubung ke database.
- [ ] Minimal 5 tabel ter-migrasi dengan relasi benar.
- [ ] Register dan login berfungsi, token JWT valid.
- [ ] Endpoint terproteksi menolak request tanpa token.
- [ ] CRUD berjalan untuk categories, recipes, ingredients, steps.
- [ ] Hanya pemilik yang dapat mengubah/menghapus resepnya.
- [ ] Format response dan kode status konsisten.
- [ ] Koleksi Bruno dapat dijalankan end-to-end.
- [ ] Struktur folder sesuai bagian 8 dan kode terbaca rapi.
- [ ] README menjelaskan cara menjalankan dan menguji.
