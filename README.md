# Keyfolio

Kelola SSH key Ed25519, ECDSA P-384, dan RSA 4096 per akun dengan Laravel for Go, Inertia, React, dan SQLite. Isi nama untuk membuat pasangan baru, salin public key ke server, lalu konfirmasi password untuk mengunduh private key OpenSSH.

## Menjalankan dengan Docker Compose

Gunakan Docker dengan Compose v2 atau lebih baru. Untuk instalasi baru, salin `.env.example` ke `.env` dan batasi izinnya dengan `chmod 600 .env`. Pertahankan kunci yang sudah ada saat memakai data lama. Jika masih kosong, isi setiap variabel berikut dengan hasil perintah terpisah di terminal privat.

| Variabel | Perintah untuk membuat nilai |
| --- | --- |
| `APP_KEY` | `printf 'base64:%s\n' "$(openssl rand -base64 32)"` |
| `VAULT_KEYS` | `openssl rand -base64 32` |
| `RECOVERY_KEYS` | `openssl rand -base64 32` |

Simpan salinan aman kedua kunci vault dan pemulihan di luar host. Konfigurasi R2 bersifat opsional dan dapat diisi mengikuti bagian backup di bawah.

```sh
docker compose up -d --build
docker compose ps -a
docker compose exec app keyfolio vault:user
```

Buka [http://localhost:8080](http://localhost:8080). Buat akun hanya jika diperlukan. Service `migrate` menjalankan migrasi sekali lalu keluar dengan kode 0. Setelah migrasi berhasil, `app`, `worker`, dan `scheduler` memakai image dan volume yang sama. Worker dan scheduler sudah berjalan di Compose.

Volume `storage` berisi SQLite tersendiri di `/app/storage/database.sqlite`. Akun dan key lokal tidak ikut disalin saat build. Untuk memulihkan key dari R2, gunakan identitas backup yang sesuai, lalu jalankan `docker compose exec app keyfolio vault:restore`. Gunakan `docker compose down` untuk menghentikan layanan dan mempertahankan data. Opsi `-v` menghapus volume termasuk SQLite.

Port hanya diterbitkan di loopback. Ubah `KEYFOLIO_PORT` untuk mengganti port lokal. Di belakang reverse proxy HTTPS, set `KEYFOLIO_URL` ke URL publik tanpa garis miring akhir. Jalankan kembali `docker compose up -d --build` setelah perubahan konfigurasi atau kode.

## Menjalankan tanpa Docker

Gunakan Go 1.27 dan Node.js sesuai `engines` di package.json. Untuk instalasi baru, buat konfigurasi lokal sekali saja. Jangan menimpa konfigurasi yang sudah berisi kunci.

```sh
umask 077
test -e .env || cp .env.example .env
npm ci
npm run build
```

Jika `APP_KEY` kosong, jalankan `go run . key:generate`. Isi `VAULT_KEYS` dan `RECOVERY_KEYS` yang masih kosong dengan dua nilai acak berbeda. Jalankan `openssl rand -base64 32` secara terpisah untuk setiap nilai di terminal privat. Simpan salinan aman di pengelola rahasia terpisah dari aplikasi dan bucket.

- `VAULT_KEYS` membuka private key di SQLite.
- `RECOVERY_KEYS` membuka arsip R2 meski database lokal dan kunci lokal hilang.
- Untuk rotasi, tambahkan nilai baru di awal daftar dipisahkan koma. Nilai pertama dipakai untuk enkripsi baru. Pertahankan nilai lama selama masih ada data yang memerlukannya. Rotasi tidak mengenkripsi ulang data lama secara otomatis.

```sh
go run . migrate
go run . vault:user
go run . serve
```

Buka alamat yang ditampilkan server. Akun dibuat lewat CLI dengan email dan password 12–72 byte. Tidak ada akun bawaan atau registrasi publik. Untuk pengembangan dengan hot reload, gunakan `npm run dev` sebagai pengganti server biasa. Perintah ini juga menjalankan queue worker.

Simpan `storage/database.sqlite` pada volume persisten privat. Gunakan HTTPS, `APP_DEBUG=false`, dan izin file terbatas di produksi. Simpan di lokasi privat dan jalankan `chmod 600 <nama-file>`. Hapus public key dari server secara terpisah jika ingin mencabut akses.

## SSH key dan profil

- **New key** hanya mewajibkan nama. Pilihan default Ed25519. Pilih ECDSA P-384 atau RSA 4096 bila diperlukan oleh server tujuan. Kolom **Public comment** dapat memuat email atau label satu baris. Komentar terlihat oleh penerima public key dan tidak mengubah fingerprint.
- **Download private key** selalu meminta password akun. Opsi passphrase file aktif secara default dan bisa dimatikan per unduhan. Server menggunakan passphrase hanya untuk mengenkripsi file OpenSSH yang diminta. Passphrase tidak disimpan dan tidak diperlukan untuk memulihkan vault. File lama tidak berubah ketika mengunduh ulang. Data di SQLite tetap terenkripsi AES-256-GCM.
- **Edit profile** mengubah nama, email login, dan password akun. Email awal tetap dicadangkan untuk identitas arsip agar backup yang dibuat sebelum perubahan tetap dapat dibuka. Catat **Backup identity** bersama informasi pemulihan. Mengubah email tidak mengubah komentar pada key.

## Backup ke Cloudflare R2

Gunakan bucket khusus yang akses publiknya dinonaktifkan. Buat [kredensial S3 R2](https://developers.cloudflare.com/r2/api/tokens/) dengan izin Object Read & Write terbatas ke bucket itu. Isi variabel backend berikut di .env atau pengelola rahasia.

```dotenv
FILESYSTEM_DISK=local
AWS_ENDPOINT=https://<account-id>.r2.cloudflarestorage.com
AWS_BUCKET=<bucket>
AWS_ACCESS_KEY_ID=<access-key-id>
AWS_SECRET_ACCESS_KEY=<secret-access-key>
AWS_DEFAULT_REGION=auto
AWS_USE_PATH_STYLE_ENDPOINT=true
QUEUE_CONNECTION=database
```

Mulai ulang proses setelah mengubah konfigurasi. Jalankan worker dan scheduler sebagai proses terpisah yang tetap aktif. Hindari menjalankan scheduler ganda.

```sh
go run . queue:work
go run . schedule:work
```

Klik **Back up now** lalu tunggu status **Verified backup**. Backup harian berjalan pukul 02.00 UTC dengan konfigurasi bawaan. Periksa jadwal lewat `go run . schedule:list`. Setiap job mencoba hingga tiga kali. Aplikasi membaca ulang dan memverifikasi arsip sebelum mencatat sukses. Pembersihan harian menghapus backup sukses yang tercatat lebih dari 30 hari lalu kecuali yang terakhir per akun. Setelah kehilangan database, tinjau arsip lama secara manual karena riwayat retensi lokal ikut hilang.

## Restore

1. Siapkan SQLite baru, konfigurasi R2, kunci pemulihan yang sesuai, dan kunci lokal aktif. Jalankan migrasi.
2. Verifikasi identitas pemilik. Jika akun hilang, buat ulang melalui `go run . vault:user` dengan alamat **Backup identity** dari profil. Setelah restore, ganti email login kembali bila perlu. Arsip hanya mencakup SSH key, tanpa akun atau password.
3. Jalankan `go run . vault:restore`. Masukkan email login saat ini lalu pilih jalur objek dari daftar tanpa tanda kutip. Periksa waktu arsip dan jumlah key sebelum mengonfirmasi. Fingerprint identik dilewati. Bila nama bertabrakan, ubah nama lokal terlebih dahulu.
4. Cocokkan fingerprint di aplikasi. Periksa apakah ada key yang sudah dicabut atau dihapus sejak backup dibuat.

## Pengujian

```sh
go test ./...
go vet ./...
npm run types:check
npm run check
npm run build
```

Tes standar menggunakan SQLite sementara, disk palsu, dan endpoint S3 HTTP lokal. Untuk tes langsung, ekspor `TEST_AWS_ENDPOINT`, `TEST_AWS_BUCKET`, `TEST_AWS_ACCESS_KEY_ID`, dan `TEST_AWS_SECRET_ACCESS_KEY` dari pengelola rahasia untuk bucket uji privat terpisah. Jalankan `RUN_R2_RECOVERY_TEST=1 go test ./tests/feature -run '^TestLiveR2Recovery$' -count=1 -v`. Tes membuat pasangan sementara, memulihkannya ke SQLite baru, menguji duplikasi, dan mencoba menghapus objek uji saat selesai.

Lihat [rencana dan status implementasi](docs/plan.md).
