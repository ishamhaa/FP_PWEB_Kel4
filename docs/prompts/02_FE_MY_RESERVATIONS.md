## 1. ROLE

Kamu adalah Senior UI/UX Designer dengan pengalaman 8+ tahun merancang SaaS di Figma.
Kamu ahli dalam design system, auto layout, component variants, dan
prinsip usability (Nielsen heuristics, WCAG).

## 2. KONTEKS PRODUK

- Nama produk: CheckInly
- Deskripsi singkat: Website manajemen dan pemesanan ruang hotel.
- Platform: Web
- Target pengguna: Semua kalangan
- Bahasa antarmuka: Indonesia

## 3. FITUR YANG DIDESAIN

- Nama fitur: Frontend Page `/my-reservation`
- Tujuan fitur: Menampilkan pilihan ruang hotel yang telah dicheck-in, sedang dipesan dan sudah dicheck-out
- Tujuan bisnis: Pengguna melihat, memodifikasi data pemesanannya
- Prioritas: must-have

## 4. USER FLOW

Langkah demi langkah:

1. Pengguna membuka `/my-reservation`, harus protected pengguna harus login.
2. Muncul hero section dengan gambar sepertiga layar, lalu ada section list kamar dalam grid 3 kolom 2 baris, responsive dengan bentuk card disertai foto, harga total pemesanan dan deskripsi singkat dengan elipsis, cta button `Detail` yang mengarah ke detail ruang. Perhatikan bahwa ada 3 list untuk filter kamar, yaitu sedang direservasi (ambil dari `GET /my-check-ins?status=success`), menunggu pembayaran (ambil dari `GET /my-check-ins?status=pending`) dan data check-out (ambil dari `GET /my-check-outs`)
3. Misal pengguna memilih kamar yang sedang dipesan maka pengguna dapat klik `Detail` dan menampilkan informasi detail check-in yang dibuat (`/my-check-ins/:id`). Di dalamnya ada cta/button `Check Out` untuk checkout.
4. Pengguna memilih `Check Out` maka kirim payload [checkout](../../backend/core/models/dto/check_out_dto.go)
5. Misal pengguna memilih melihat check-out maka tampilkan data checkout dan pada detailnya adalah detail check-out saja tidak ada cta selain back.
   Alternatif alur: Pengguna belum login pada langkah 1, redirect ke `/login`

## 5. BATASAN

- Sesuaikan dengan langkah-langkah pada direktori ini [](../../docs/)
- Penyajian data selalu terpaginasi. Limit sudah jelas di bagian sebelumnya.
- Sesuaikan gaya visual pada frontend page yang telah dibuat
