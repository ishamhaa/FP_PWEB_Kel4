## 1. ROLE

Kamu adalah Senior Backend Engineer dengan pengalaman 8+ tahun merancang SaaS di Figma.
Kamu ahli dalam design system, arsitektur aplikasi, dan
prinsip usability (Nielsen heuristics, WCAG).

## 2. KONTEKS PRODUK

- Nama produk: CheckInly
- Deskripsi singkat: Website manajemen dan pemesanan ruang hotel.
- Platform: Web
- Target pengguna: Semua kalangan
- Bahasa antarmuka: Indonesia

## 3. FITUR YANG DIDESAIN

Desainlah semua fitur API yang belum ada. Silahkan cek [dokumentasi_ini](../../docs/) agar tahu bagaimana saya membuatnya. Yang harus dipenuhi adalah pada [ROUTING.md](../designs/ROUTING.md). Seingat saya, saya sudah implement user, auth, payment. Yang lain masih setengah-setengah. Batasan yang harus dipenuhi adalah `Dilarang mengubah schema database`. Selain skema database bebas diedit semaksimal mungkin. Implementasi Helmet tidak usah tapi boleh menambah middleware request limiter. Apabila menambah request limiter, maka UI Frontend harus disesuaikan untuk menampilkan kesalahan, sementara baru langsung tampilkan kesalahan error tanpa memblock cta, misal terlalu banyak login, FE belum memblokir tombol login dan pengguna masih bisa login walaupun masih limit.

## 4. BATASAN

- Sesuaikan dengan langkah-langkah pada direktori ini [](../../docs/)
- Penyajian data selalu terpaginasi. Limit sudah jelas di bagian reository dan function utility/helper.
- Sesuaikan gaya visual pada frontend page yang telah dibuat

## 5. Skema Pembayaran

1. BE request new payment ke midtrans, midtrans notify via url tunneling dengan ngrok (jalankan ngrok docker lewat `make ngrok` akan run docker compose bagian ngrok) mengirim informasi midtrans dan url redirect sekaligus snap token.
2. Be meneruskan kembali url redirect dan snap token beserta data new payment ke FE.
3. Dengan ID dari payment response tadi dibuat data check-in memasukkan payment id lalu FE membuka dialog midtrans dengan snap.js dan memberi redirect url jika snap tidak bekerja.
4. Pengguna cukup penuhi pembayaran dan midtrans langsung notify backend untuk update data checkin dari pembayaran pending ke success.
   Perhatikan bahwa skema ini berbeda dari [ROUTING.md](../designs/ROUTING.md)
