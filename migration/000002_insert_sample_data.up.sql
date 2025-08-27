-- migrations/000002_insert_sample_data.up.sql
INSERT INTO faqs (question, answer, category, keywords) VALUES
('Bagaimana cara reset password?', 
 'Untuk reset password, klik "Lupa Password" di halaman login, masukkan email Anda, dan ikuti instruksi yang dikirim ke email.', 
 'Account', 
 'reset password lupa kata sandi email login'),

('Jam operasional customer service?', 
 'Customer service kami beroperasi Senin-Jumat 08:00-17:00 WIB, Sabtu 09:00-15:00 WIB.', 
 'Support', 
 'jam buka operasional customer service support waktu'),

('Cara menghubungi support?', 
 'Anda bisa menghubungi support melalui email support@company.com atau telepon (021) 1234-5678.', 
 'Support', 
 'kontak support email telepon hubungi bantuan'),

('Bagaimana cara mengubah profil?', 
 'Masuk ke akun Anda, klik menu "Profil" atau "Settings", lalu edit informasi yang ingin diubah dan klik "Simpan".', 
 'Account', 
 'ubah profil edit akun settings pengaturan'),

('Cara melakukan pembayaran?', 
 'Kami menerima pembayaran melalui transfer bank, kartu kredit, e-wallet (OVO, GoPay, Dana), dan COD untuk area tertentu.', 
 'Payment', 
 'bayar pembayaran transfer bank kartu kredit ewallet ovo gopay dana cod'),

('Status pengiriman bagaimana cara ceknya?', 
 'Anda bisa cek status pengiriman di menu "Pesanan Saya" atau melalui nomor resi yang dikirim via email/SMS.', 
 'Shipping', 
 'status pengiriman cek resi pesanan tracking'),

('Kebijakan return/pengembalian barang?', 
 'Barang dapat dikembalikan dalam 7 hari setelah diterima, dalam kondisi asli dan belum digunakan. Biaya return ditanggung pembeli.', 
 'Return', 
 'return pengembalian barang refund kembali'),

('Cara mendaftar akun baru?', 
 'Klik "Daftar" di halaman utama, isi form dengan email, password, dan data diri. Verifikasi email Anda untuk mengaktifkan akun.', 
 'Account', 
 'daftar register akun baru signup'),

('Lupa username atau email login?', 
 'Hubungi customer service dengan menyertakan nomor telepon yang terdaftar untuk bantuan recovery akun.', 
 'Account', 
 'lupa username email login recovery akun'),

('Promo dan diskon apa saja yang tersedia?', 
 'Cek halaman "Promo" untuk melihat penawaran terkini. Subscribe newsletter untuk mendapat info promo eksklusif.', 
 'Promotion', 
 'promo diskon penawaran newsletter voucher');