# Evermos Mini Project — REST API Toko Online

Tugas akhir Virtual Internship Backend Developer Evermos. REST API untuk marketplace sederhana: setiap user yang mendaftar otomatis memiliki toko, bisa menjual produk, dan bisa membeli produk dari toko lain.

## Fitur

- Register & login dengan **JWT**; toko otomatis dibuat saat register
- Email dan no telepon unik
- Kelola profil, alamat kirim, toko, produk, dan transaksi
- Kategori hanya dapat dikelola **admin** (status admin diatur langsung di database)
- **Upload file**: foto toko dan foto produk (jpg/png/webp, maks 2 MB, dicek dari isi file)
- **Pagination** dan **filtering** pada toko, produk, dan transaksi
- **Otorisasi kepemilikan**: user tidak dapat melihat atau mengubah data milik user lain
- Transaksi dalam satu **DB transaction**: stok dikunci dan dikurangi, data produk disimpan ke `log_produk` sebagai riwayat, rollback jika ada yang gagal
- Data provinsi/kota dari [API Wilayah Indonesia](https://www.emsifa.com/api-wilayah-indonesia/)
- **Clean architecture** (handler → usecase → repository)

## Tech Stack

Go · Fiber v2 · GORM · MySQL · golang-jwt · bcrypt · go-playground/validator

## Struktur Proyek

```
cmd/main.go                    # entry point & wiring dependency
internal/
  config/                      # load .env, koneksi & migrasi database
  domain/                      # entity, interface repository & service
  dto/                         # bentuk request & response JSON
  repository/                  # akses database (GORM)
  usecase/                     # logika bisnis & cek kepemilikan data
  delivery/http/
    handler/                   # parsing request & response
    middleware/                # JWT & AdminOnly
    router.go                  # daftar route
  pkg/                         # helper: jwt, hash, response, pagination, upload, wilayah, validator
scripts/e2e_test.py            # uji end-to-end seluruh endpoint
postman/                       # Postman collection
uploads/                       # file hasil upload
```

Alur dependency hanya ke dalam: `handler → usecase → repository`. Usecase bergantung pada interface di `domain`, bukan pada GORM atau Fiber.

## Menjalankan

**Prasyarat:** Go 1.22+ dan MySQL 8 (misalnya dari Laragon).

1. Buat database:
   ```sql
   CREATE DATABASE evermos_mini CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   ```
2. Salin konfigurasi dan isi `JWT_SECRET` dengan string acak yang panjang:
   ```bash
   cp .env.example .env
   ```
3. Jalankan server (tabel dibuat otomatis saat start):
   ```bash
   go run ./cmd
   ```
   Server berjalan di `http://localhost:8000`.

### Konfigurasi `.env`

| Variabel | Default | Keterangan |
|---|---|---|
| `APP_PORT` | `8000` | Port server |
| `BASE_URL` | `http://localhost:8000` | Dipakai untuk membentuk URL foto |
| `DB_HOST`, `DB_PORT` | `127.0.0.1`, `3306` | |
| `DB_USER`, `DB_PASS` | `root`, kosong | |
| `DB_NAME` | `evermos_mini` | |
| `JWT_SECRET` | — | **Wajib diisi** |
| `JWT_EXPIRE_HOURS` | `24` | Masa berlaku token |

### Menjadikan user sebagai admin

```sql
UPDATE user SET is_admin = 1 WHERE id = 1;
```

Status admin dicek ke database pada setiap request, jadi langsung berlaku tanpa login ulang.

## Endpoint

Base URL: `http://localhost:8000/api/v1` (route yang sama juga tersedia tanpa prefix `/api/v1`).
Token dikirim di header `token: <jwt>` atau `Authorization: Bearer <jwt>`.

Keterangan: 🔓 publik · 🔑 perlu login · 👑 khusus admin

| Method | Path | Akses | Keterangan |
|---|---|---|---|
| POST | `/auth/register` | 🔓 | Daftar user + toko otomatis |
| POST | `/auth/login` | 🔓 | Login dengan `no_telp` & `kata_sandi` |
| GET | `/user` | 🔑 | Profil sendiri |
| PUT | `/user` | 🔑 | Ubah profil sendiri |
| GET | `/user/alamat` | 🔑 | Daftar alamat sendiri, filter `judul_alamat` |
| GET | `/user/alamat/:id` | 🔑 | Detail alamat |
| POST | `/user/alamat` | 🔑 | Tambah alamat |
| PUT | `/user/alamat/:id` | 🔑 | Ubah alamat |
| DELETE | `/user/alamat/:id` | 🔑 | Hapus alamat |
| GET | `/toko/my` | 🔑 | Toko sendiri |
| GET | `/toko` | 🔑 | Daftar toko, pagination + filter `nama` |
| GET | `/toko/:id_toko` | 🔑 | Detail toko |
| PUT | `/toko/:id_toko` | 🔑 | Ubah toko (form-data: `nama_toko`, `photo`), hanya pemilik |
| GET | `/category` | 🔓 | Daftar kategori, filter `search` |
| GET | `/category/:id` | 🔓 | Detail kategori |
| POST | `/category` | 👑 | Tambah kategori |
| PUT | `/category/:id` | 👑 | Ubah kategori |
| DELETE | `/category/:id` | 👑 | Hapus kategori |
| GET | `/product` | 🔓 | Daftar produk, pagination + filter |
| GET | `/product/:id` | 🔓 | Detail produk |
| POST | `/product` | 🔑 | Tambah produk ke toko sendiri (form-data, 1–5 file `photos`) |
| PUT | `/product/:id` | 🔑 | Ubah produk, hanya pemilik toko |
| DELETE | `/product/:id` | 🔑 | Hapus produk, hanya pemilik toko |
| GET | `/trx` | 🔑 | Daftar transaksi sendiri, pagination + filter `search` (kode invoice) |
| GET | `/trx/:id` | 🔑 | Detail transaksi sendiri |
| POST | `/trx` | 🔑 | Buat transaksi |
| GET | `/provcity/listprovincies` | 🔓 | Daftar provinsi |
| GET | `/provcity/listcities/:prov_id` | 🔓 | Daftar kota di provinsi |
| GET | `/provcity/detailprovince/:prov_id` | 🔓 | Detail provinsi |
| GET | `/provcity/detailcity/:city_id` | 🔓 | Detail kota |

### Pagination & filter

- Pagination: `?page=1&limit=10` (default `limit` 10, maksimal 100)
- `GET /product`: `nama_produk`, `category_id`, `toko_id`, `min_harga`, `max_harga` (berdasarkan `harga_konsumen`)
- `GET /toko`: `nama`
- `GET /trx`: `search` (kode invoice)

### Contoh body transaksi

```json
{
  "method_bayar": "bca",
  "alamat_kirim": 1,
  "detail_trx": [
    { "product_id": 2, "kuantitas": 1 },
    { "product_id": 3, "kuantitas": 2 }
  ]
}
```

### Format response

```json
{ "status": true, "message": "Succeed to GET data", "errors": null, "data": {} }
```

```json
{ "status": false, "message": "Failed to POST data", "errors": ["email sudah terdaftar"], "data": null }
```

Kode status: `400` input tidak valid, `401` token tidak ada/tidak valid, `403` bukan pemilik/bukan admin, `404` data tidak ditemukan, `409` data bentrok (duplikat atau masih dipakai).

## Aturan bisnis

- Data milik user lain (alamat, transaksi) dibalas `404` agar id-nya tidak bisa ditebak. Toko dan produk bersifat publik, jadi upaya mengubah milik orang lain dibalas `403`.
- `harga_reseller` tidak boleh lebih besar dari `harga_konsumen`.
- User tidak dapat membeli produk dari tokonya sendiri.
- Produk yang sama dalam satu transaksi digabung menjadi satu item.
- Riwayat transaksi menampilkan data produk dari `log_produk` (saat dibeli), sehingga tidak berubah walaupun produk diedit atau dihapus.
- Alamat yang sudah dipakai transaksi dan kategori yang masih dipakai produk tidak dapat dihapus.

## Pengujian

**Script end-to-end** (server harus jalan, butuh Python 3 dan perintah `mysql`):

```bash
python scripts/e2e_test.py --base http://localhost:8000/api/v1 --db evermos_mini
```

Script membuat user baru setiap dijalankan dan menguji seluruh endpoint, termasuk otorisasi, rollback transaksi, dan pembelian paralel.

**Postman:** import `postman/Evermos-Mini.postman_collection.json`. Jalankan request **Login** terlebih dahulu; token otomatis tersimpan ke variabel `{{token}}`.

## Lisensi

Dirilis di bawah [MIT License](LICENSE).
