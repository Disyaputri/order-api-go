# Order API (Go, Gin, MySQL, logrus)

REST API Go + MySQL untuk mengelola order (CRUD), dengan clean architecture.

## Endpoint
| Method | Path | Fungsi |
|---|---|---|
| GET | /orders | daftar order |
| POST | /orders | buat order |
| GET | /orders/:id | detail order |
| PUT | /orders/:id | ubah order |
| DELETE | /orders/:id | hapus order |

## Struktur folder
```
domain/      struktur data, error, interface (inti, tanpa database/HTTP)
usecase/     logika bisnis + validasi input
repository/  query MySQL
delivery/    router + handler HTTP
ddl.sql      DDL tabel orders + data contoh
main.go      menyambungkan semua lapisan
```

## Logging

Setiap request dicatat dengan logrus (metode, alamat, status, lama proses, IP).
Level log mengikuti status: 5xx = error, 4xx = warning, lainnya = info.

| Variabel | Nilai | Fungsi |
| --- | --- | --- |
| LOG_FORMAT | text (bawaan) atau json | bentuk keluaran log |
| LOG_LEVEL | debug, info (bawaan), warn, error | batas level yang ditampilkan |

## Menjalankan lokal
1. Jalankan `ddl.sql` di MySQL.
2. `cp .env.example .env`, isi `DB_*` sesuai database.
3. `go mod tidy` lalu `go run .`
4. Tes: `go test ./...`
