# Manajemen CCTV

Modul tambahan pada `/cctv`, menggunakan kamera dan Area yang sudah ada. Parent Manajemen CCTV memiliki dua menu: Kamera CCTV (`/cctv/cameras`) dan Pengaturan CCTV (`/cctv/settings`). Pengaturan CCTV membuka tab pertama yang dapat diakses pengguna, dengan tab Area, Lantai, Jenis Kamera, Server/NVR, Tingkat Keamanan, dan Referensi Pilihan. Tab menggunakan halaman yang sudah ada dan mendukung tautan langsung; navigasi tab dapat digeser pada layar kecil. Tab dan menu mengikuti permission pengguna. Alamat lama `/master/cameras` tetap tersedia untuk kompatibilitas, tanpa submenu terpisah. Seluruh data pendukung dan inventaris dibatasi store melalui middleware `storescope`, termasuk validasi pilihan di server dan foreign key gabungan pada database.

## Aktivasi

Terapkan `migrations/000015_add_cctv_inventory.up.sql` sekali pada database yang sudah memiliki master CCTV. Migrasi menambahkan indeks pada `master_kamera` dan dua tabel baru; tidak mengubah atau menghapus baris kamera lama. Tidak ada seed otomatis atau kategori keamanan yang diasumsikan berlaku untuk semua store.

## Menu

- Area: master yang sudah ada, dikelompokkan dalam Manajemen CCTV. Hak akses Area tetap mengikuti permission `areas.*`.
- Kamera CCTV: satu menu kamera dan detail inventaris. Seluruh kamera lama otomatis muncul melalui LEFT JOIN. Kamera baru dibuat bersama detailnya dalam satu transaksi. Nama saat ini, kode, store, dan area kamera lama tetap berasal dari master kamera; nama baru disimpan terpisah.
- Lantai, Jenis Kamera, Server / NVR, Tingkat Keamanan: tambah, edit, hapus data per store. Store dan jenis master tidak dapat dipindahkan melalui form edit. Data yang digunakan kamera dilindungi dari penghapusan.
- Referensi Pilihan: dokumentasi enum delapan arah mata angin, standar ON, dan status aktual. Enum dipilih langsung pada formulir kamera.

Hak akses mengikuti permission kamera yang sudah tersedia: `cameras.view`, `cameras.create`, `cameras.update`, `cameras.delete`. Superadmin dapat melihat semua store; pengguna biasa hanya store aktif. Tidak ada pemberian permission baru secara otomatis.

IP kamera unik per store. Channel, bila diisi, wajib memiliki server dan unik pada server di store tersebut. IP server wajib valid saat membuat atau mengedit Server / NVR. Seluruh master tambahan bersifat opsional pada detail kamera agar data lama dapat dilengkapi bertahap. Detail belum tersimpan tidak dianggap memiliki standar ON yang telah dikonfirmasi.

Status aktual dicatat manual; tidak ada polling otomatis ke kamera. Jam operasional dan jadwal khusus memerlukan catatan hari dan jam, maksimal 500 karakter. Satu baris kamera mewakili satu unit fisik; jumlah dihitung otomatis. Ring keamanan belum ditambahkan dan tidak disamakan dengan tingkat keamanan.

Rollback melalui `000015_add_cctv_inventory.down.sql` menghapus data tambahan di dua tabel baru, namun tetap mempertahankan master kamera lama.

## Verifikasi

`go test ./...` untuk seluruh paket. Pengujian database lokal memakai database acak terisolasi dan tidak mengubah database pada `.env`:

```powershell
$env:MKSIAGA_INTEGRATION='1'
go test ./internal/storescope -run TestStoreMastersIntegration -count=1
```
