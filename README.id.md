# Tautan pendek

Layanan kecil yang membuat tautan pendek, beserta semua yang kata orang dibutuhkan kalau ramai: cache, server kedua, antrean, salinan database, dan membagi datanya. Masing-masing dibangun, dirusak, dan diukur.

Repo ini bagian dari seri *Merancang Sistem dari Nol* di [raqolbi.my.id](https://raqolbi.my.id/id/notes/series/system-design/). Setiap bagian punya tag, `part-01` sampai `part-11`.

Yang dibutuhkan: Go 1.27 dan Docker.

```sh
docker compose up -d --wait
go test ./...
go run ./parts/01
```

Tes yang butuh database hanya jalan kalau Anda menyebutkan tempatnya: `DATABASE_URL=postgres://shop:shop@localhost:5440/links go test ./...`

| Folder | Isinya |
| --- | --- |
| `cmd/links` | layanannya |
| `cmd/load` | pengunjung, sebanyak yang Anda mau |
| `cmd/door` | berdiri di depan dua server dan mengantar pengunjung ke yang jalan |
| `internal/` | bagian-bagian penyusunnya |
| `parts/` | satu program per bagian, yang mencetak tabel di artikelnya |

Program di `parts/` dan tesnya mengosongkan tabel yang mereka pakai. Jadi jangan arahkan `DATABASE_URL` ke database yang Anda sayangi.

Angka di artikel diukur di mesin kecil dengan dua inti prosesor, tempat layanan, database, dan pengunjungnya berjalan bersama. Angka Anda akan berbeda, dan untuk itulah programnya ada di sini.

Kode ini untuk belajar. Di sistem Anda sendiri, pakailah yang sudah ada: Caddy untuk pintunya, `golang.org/x/sync/singleflight` untuk satu pertanyaan itu, dan sering kali cukup PostgreSQL untuk sisanya.

*English: [README.md](README.md)*
