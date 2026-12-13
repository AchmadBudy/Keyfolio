# Rencana SSH Key Manager

Pengguna cukup memasukkan nama seperti `laptop-kerja`. Aplikasi membuat pasangan SSH key, menampilkan public key untuk disalin ke server, dan menyediakan unduhan private key untuk perangkat pengguna. Backup ke Cloudflare R2 memungkinkan pengguna memulihkan pasangan yang sama saat penyimpanan lokal hilang.

## Status dan batas MVP

Panduan instalasi, worker, konfigurasi R2, serta uji pemulihan tersedia di [README](../README.md). Uji lokal memakai disk palsu dan server S3 HTTP terisolasi. Pengujian bucket R2 asli memerlukan kredensial bucket uji.

- [x] Gunakan SQLite melalui `DATABASE_URL=sqlite:storage/database.sqlite`. Jalankan `go run . migrate` setelah menyiapkan environment. Simpan direktori database di volume persisten di luar web root.
- [x] Siapkan login dan pembatasan akses per pemilik.
- [x] Buat, tampilkan, ubah nama, unduh, dan hapus key.
- [x] Tambahkan backup manual ke R2 dan pemulihan melalui CLI.
- [x] Tambahkan backup harian setelah alur pemulihan teruji.

Format OpenSSH mendukung Ed25519 (default), ECDSA P-384, dan RSA 4096. Impor key lama, berbagi antar akun, dan pengelolaan akses server berada di luar cakupan awal. Menghapus key lokal tidak mencabut public key yang sudah terpasang di server.

## 1. Identitas dan penyimpanan

Gunakan model User yang sudah ada. Tambahkan login, logout, dan cara membuat akun pertama melalui CLI. Lindungi seluruh rute key dan backup dengan autentikasi. Ambil pemilik dari sesi dan periksa kebijakan akses untuk setiap objek.

Tambahkan migrasi baru ke `database/migrations/migrations.go`.

| Tabel | Kolom utama | Aturan |
| --- | --- | --- |
| `ssh_keys` | `id`, `user_id`, `name`, `public_key`, `fingerprint`, `private_key_ciphertext`, `key_version`, timestamps | Foreign key ke users. Nama dan fingerprint masing-masing unik per pemilik. |
| `backups` | `id`, `user_id`, `object_key`, `status`, `completed_at`, `error_code`, timestamps | Satu baris per percobaan logis. Gunakan ID acak untuk objek dan kode galat yang aman ditampilkan. |

Buat pasangan di backend memakai generator acak kriptografis. Enkripsi private key sebelum menulis ke SQLite menggunakan AES-256-GCM dengan nonce unik yang disimpan bersama ciphertext. Ikat ciphertext ke pemilik dan fingerprint melalui authenticated data. Simpan kunci enkripsi berversi di luar database dan repositori. Jika kunci enkripsi tidak tersedia, batalkan operasi tanpa menyimpan plaintext.

Menu profil mendukung perubahan nama, email login, dan password setelah konfirmasi password saat ini. Saat email login pertama kali berubah, simpan alamat asal di `users.archive_email` sebagai identitas tetap arsip. Alamat tersebut tidak dapat dipakai akun lain. Untuk instalasi baru, buat akun dengan alamat identitas arsip sebelum memulihkan key.

## 2. Alur pengguna

1. Halaman daftar menampilkan nama, fingerprint SHA-256, tanggal pembuatan, dan status backup terakhir. Hanya nama yang wajib. Algoritma dan komentar publik satu baris bersifat opsional. Pangkas spasi dan tolak nama kosong, lebih dari 100 karakter, atau duplikat.
2. Setelah berhasil, buka detail dengan tombol salin public key dan unduh private key. Hitung fingerprint dari public key. Mengubah nama harus mempertahankan pasangan dan fingerprint.
3. Untuk unduhan, tawarkan passphrase file opsional tanpa menyimpannya, minta konfirmasi password akun, batasi frekuensi, lalu kirim file langsung melalui POST dengan `Cache-Control: no-store`. Gunakan nama file aman. Ingatkan pengguna agar menjaga file dan mengatur izin lokal `0600`.
4. Sebelum menghapus, jelaskan bahwa backup lama masih dapat berisi key tersebut sampai masa retensi berakhir. Minta konfirmasi nama.

Kirim hanya field yang diperlukan ke Inertia. Jangan masukkan private key, ciphertext, password, atau kredensial R2 ke props, log, flash, payload job, maupun pesan error.

## 3. Backup dan pemulihan

- Konfigurasikan disk S3 khusus bucket R2 privat di backend. Batasi token ke bucket backup sesuai [panduan autentikasi R2](https://developers.cloudflare.com/r2/api/tokens/). Pertahankan disk lokal untuk kebutuhan aplikasi lain.
- Tombol **Backup sekarang** membuat record pending dan mengantrekan ID backup. Job membaca snapshot konsisten seluruh key pemilik, lalu menutup transaksi SQLite sebelum menghubungi R2.
- Buat arsip berversi berisi identitas pemilik, waktu, nama, public key, fingerprint, dan private key. Dekripsi hanya di memori lalu enkripsi seluruh arsip dengan kunci pemulihan terpisah sebelum upload. Jangan unggah file SQLite atau menulis arsip plaintext ke disk.
- Gunakan jalur `backups/v1/<uuid>.enc`. Verifikasi objek dengan membaca kembali dan memeriksa autentikasi arsip sebelum menandai sukses. Retry terbatas memakai ID yang sama. Jika gagal, tampilkan status gagal dan pertahankan backup sukses sebelumnya.
- Simpan salinan kunci pemulihan beserta versinya di tempat aman di luar host dan bucket. Tanpa kunci tersebut arsip tidak bisa dipulihkan. Ikuti [panduan penyimpanan kriptografis OWASP](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html).
- Sediakan CLI untuk daftar objek dan restore meski tabel backup lokal hilang. Operator memilih arsip dan akun tujuan yang sudah diverifikasi. Mode pratinjau memeriksa versi, integritas, pemilik, dan kecocokan setiap pasangan sebelum ada penulisan. Lewati fingerprint identik, batalkan konflik nama, dan jangan menimpa key yang sudah ada.
- Setelah konfirmasi, enkripsi ulang dengan kunci lokal aktif dan simpan dalam satu transaksi. Uji pemulihan ke SQLite baru sebelum mengaktifkan jadwal harian. Retensi default 30 hari dengan perlindungan untuk backup sukses terakhir.

## Kriteria selesai

- [x] Tes HTTP membuktikan tamu dan akun lain tidak bisa melihat, mengubah, mengunduh, menghapus, atau mencadangkan key milik pengguna lain.
- [x] Public key hasil derivasi dari file unduhan cocok dengan yang ditampilkan. Tes nama duplikat, rename, dan hapus lulus.
- [x] Tes memastikan SQLite dan objek pada simulator S3 tidak menyimpan private key plaintext. Respons halaman dan log bebas dari materi rahasia.
- [x] Uji job dengan disk palsu untuk upload gagal, retry, dan verifikasi. Uji arsip rusak, kunci pemulihan salah, dan konflik nama tanpa perubahan parsial.
- [x] `TestLiveR2Recovery` berhasil memulihkan key uji dari Cloudflare R2 ke SQLite baru. Fingerprint hasil unduhan cocok, restore kedua tidak membuat duplikat, dan objek uji dihapus.
- [x] Jalankan `go test ./...`, `go vet ./...`, `npm run types:check`, `npm run check`, dan `npm run build` setelah implementasi penuh.
