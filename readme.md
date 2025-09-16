# Reason
Memilih go dan gin:
- Secara experience lebih banyak menggunakan ini
- Memilih go karena memiliki performa dan efisien karena Goroutines jauh lebih ringan di banding OS thread
- Konkuren membantu proses lebih aman dan scalable
- secara framework gin lebih populer 

# Pertanyaan Tambahan
# Bagaimana Anda memastikan bahwa operasi kredit dan debit bersifat atomic?
lakukan semua perubahan saldo dan pencatatan (ledger) dalam 1 transaksi DB + row-level locking + single-statement update bila memungkinkan dan hanya 1 statement yang mengubah saldo + mengembalikan hasil akhir (RETURNING), menghindari jeda antara SELECT dan UPDATE.


# Jelaskan potensi race condition yang mungkin terjadi dalam sistem ini dan bagaimana Anda mengatasinya.
- Dua request bersamaan membaca saldo lama yang sama, lalu sama-sama menulis hasil penjumlahan → salah satu penambahan “hilang”. Ini bisa terjadi jika logika pakai:
SELECT balance FROM users WHERE id=?
UPDATE users SET balance = balance + ? WHERE id=?

- Dua debit bersamaan melihat saldo cukup, keduanya mengurangi → saldo bisa minus. Terutama jika guard “saldo >= amount” dicek di aplikasi, bukan di SQL atomik.

- Retry/duplicate (idempotency)
Kegagalan jaringan / timeout bisa membuat klien me-retry permintaan kredit → transaksi tercatat dua kali kalau tidak ada idempotency key.

# Solusi saya mengatasinya
- Semua mutasi saldo dilakukan di dalam 1 transaksi databas(BEGIN…COMMIT). Update saldo dan insert transaksi selalu berhasil/gagal bersama.
- Kunci baris per-user (row lock) sebelum menghitung saldo:
SELECT (balance*100)::bigint FROM users WHERE id=$1 FOR UPDATE;
- Aritmetika integer (cents) di SQL saya konversi balance ⇄ cents saat operasi: (balance*100)::bigint. Ini menghindari kesalahan pembulatan.


# Bagaimana Anda akan mengimplementasikan rollback mekanisme jika terjadi kegagalan di tengah proses transaksi?
- Semua langkah mutasi saldo & pencatatan transaksi dibungkus 1 transaksi DB (BEGIN…COMMIT).
- Di Go, pakai database/sql → BeginTx → defer rollback → kalau semua langkah sukses, baru Commit().

# Create User
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"username":"josh"}'

# Credit
curl -X POST http://localhost:8080/api/transactions/credit \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"amount":1000.00}'

# Debit
curl -X POST http://localhost:8080/api/transactions/debit \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"amount":50.00}'


