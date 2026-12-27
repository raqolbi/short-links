# Tautan pendek untuk struk

Memendekkan alamat yang panjang, dan mengantar siapa pun yang membuka yang pendek ke yang panjang.

## Angka

| | Sekarang, 2.000 toko | Yang sanggup satu server kecil |
| --- | --- | --- |
| tautan dibuat, jam teramai | 15 per detik | 5.000 per detik |
| tautan dibuka, jam teramai | 9 per detik | 12.000 per detik |
| sebuah promosi, 100.000 orang dalam lima menit | 330 per detik | 12.000 per detik |
| tautan setelah setahun | 131 juta, 21 GB | |

## Yang boleh salah, dan yang tidak

- Sebuah tautan tidak pernah mengarah ke struk orang lain. Jadi kodenya acak, sepuluh huruf, dan unik di database.
- Kalau kita bilang sebuah tautan sudah dibuat, ia ada. Jadi ia masuk database sebelum kita menjawab.
- Jumlah kunjungan boleh tertinggal satu detik, dan kehilangan detik terakhir kalau sebuah server jatuh.
- Tautan yang diubah boleh memperlihatkan alamat lamanya selama satu menit.

## Rancangan

- Dua server dengan program yang sama, di belakang Caddy. Masing-masing mengingat 10.000 tautan yang terakhir dibuka.
- Satu database PostgreSQL, dengan salinan di gedung lain. Setiap malam backup, dan setiap bulan satu di antaranya kita kembalikan.
- Tautan baru diperiksa belakangan: pekerjaannya ada di database yang sama.

## Kalau ada yang hilang

| Apa | Yang dirasakan pengunjung |
| --- | --- |
| salah satu server | tidak ada |
| databasenya | tautan yang ramai masih bisa dibuka selama satu menit, selebihnya gagal. Salinannya mengambil alih dengan tangan, dalam sekitar sepuluh menit |
| layanan yang memeriksa alamat | tidak ada. Pekerjaannya menunggu, dan dicoba lagi semakin jarang |
| Caddy | semuanya mati. Untuk sekarang diterima |

## Belum sekarang

| Apa | Lihat lagi kalau |
| --- | --- |
| cache terpisah | databasenya lebih sibuk dari separuh kemampuannya |
| membagi data | disk satu mesin terlalu kecil, tidak sebelum 1 TB |
| salinan yang mengambil alih sendiri | berhenti sepuluh menit lebih mahal daripada mesin ketiga |
