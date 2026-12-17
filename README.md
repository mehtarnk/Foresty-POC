# PoC Mini Riset FORESTY Lab 2026/2027 - Web Exploitation (SQLi vs Prepared Statement)

Seluruh kode dan skrip pengujian di bundel ini langsung terhubung ke skema & data bawaan **`bioskop_vvi`** (`bioskop-vvi-SBD_2.sql`) tanpa membuat database atau tabel dummy baru.

## Penyesuaian Skema (`bioskop_vvi`)
1. **Autentikasi (`/login` & `/api/login`)**:
   - Mengquery `SELECT id_member, nama_member, email FROM table_member WHERE email = ... AND kata_sandi = ...`.
   - Contoh akun bawaan yang memiliki riwayat tiket lengkap: **`dewi.m@email.com`** / **`pass123`** (`MBR0004`, memiliki 16 tiket termasuk *Memento* dan *The Silence of the Lambs*).
2. **Pencarian Tiket & Film (`/dashboard` & `/api/search`)**:
   - Mengikuti relasi skema SBD: `tiket` $ightarrow$ `pembelian` (`id_member`) $ightarrow$ `jadwal_tayang` (`id_jadwal`) $ightarrow$ `film` (`id_film`).
   - Kolom `SELECT` tepat 2 kolom (`f.judul_film` dan detail tiket/transaksi), sehingga payload `UNION SELECT` 2 kolom langsung bekerja pada mode *Vulnerable*.

## Cara Menjalankan
1. Pastikan database `bioskop_vvi` dari `bioskop-vvi-SBD_2.sql` sudah terimpor di MariaDB lokal (`127.0.0.1:3306`).
2. Jalankan server Go di folder bundel ini:
   ```bash
   go mod tidy
   go run main.go
   ```
3. Buka `http://127.0.0.1:8080/login`, atau jalankan benchmark otomatis di terminal kedua:
   ```bash
   python benchmark.py
   ```
