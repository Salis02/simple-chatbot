// cmd/seeder/main.go
package main

import (
    "chatbot-fuzzy/internal/config"
    "chatbot-fuzzy/internal/database"
    "log"
)

func main() {
    // Load configuration
    cfg := config.Load()

    // Connect to database
    db, err := database.NewConnection(cfg.DatabaseURL)
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    defer db.Close()

    // Create table
    createTableSQL := `
    CREATE TABLE IF NOT EXISTS faqs (
        id INT AUTO_INCREMENT PRIMARY KEY,
        question VARCHAR(500) NOT NULL,
        answer TEXT NOT NULL,
        category VARCHAR(100),
        keywords TEXT,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
        
        INDEX idx_question (question),
        INDEX idx_keywords (keywords(255)),
        INDEX idx_category (category)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`

    _, err = db.Exec(createTableSQL)
    if err != nil {
        log.Fatal("Failed to create table:", err)
    }
    log.Println("✅ Table 'faqs' created successfully")

    // Check if data already exists
    var count int
    err = db.QueryRow("SELECT COUNT(*) FROM faqs").Scan(&count)
    if err != nil {
        log.Fatal("Failed to count existing data:", err)
    }

    if count > 0 {
        log.Printf("⚠️  Data already exists (%d records). Skipping seeder.", count)
        return
    }

    // Insert sample data
    sampleData := []struct {
        question string
        answer   string
        category string
        keywords string
    }{
        {
            question: "Bagaimana cara reset password?",
            answer:   "Untuk reset password, klik \"Lupa Password\" di halaman login, masukkan email Anda, dan ikuti instruksi yang dikirim ke email.",
            category: "Account",
            keywords: "reset password lupa kata sandi email login",
        },
        {
            question: "Jam operasional customer service?",
            answer:   "Customer service kami beroperasi Senin-Jumat 08:00-17:00 WIB, Sabtu 09:00-15:00 WIB.",
            category: "Support",
            keywords: "jam buka operasional customer service support waktu",
        },
        {
            question: "Cara menghubungi support?",
            answer:   "Anda bisa menghubungi support melalui email support@company.com atau telepon (021) 1234-5678.",
            category: "Support",
            keywords: "kontak support email telepon hubungi bantuan",
        },
        {
            question: "Bagaimana cara mengubah profil?",
            answer:   "Masuk ke akun Anda, klik menu \"Profil\" atau \"Settings\", lalu edit informasi yang ingin diubah dan klik \"Simpan\".",
            category: "Account",
            keywords: "ubah profil edit akun settings pengaturan",
        },
        {
            question: "Cara melakukan pembayaran?",
            answer:   "Kami menerima pembayaran melalui transfer bank, kartu kredit, e-wallet (OVO, GoPay, Dana), dan COD untuk area tertentu.",
            category: "Payment",
            keywords: "bayar pembayaran transfer bank kartu kredit ewallet ovo gopay dana cod",
        },
        {
            question: "Status pengiriman bagaimana cara ceknya?",
            answer:   "Anda bisa cek status pengiriman di menu \"Pesanan Saya\" atau melalui nomor resi yang dikirim via email/SMS.",
            category: "Shipping",
            keywords: "status pengiriman cek resi pesanan tracking",
        },
        {
            question: "Kebijakan return/pengembalian barang?",
            answer:   "Barang dapat dikembalikan dalam 7 hari setelah diterima, dalam kondisi asli dan belum digunakan. Biaya return ditanggung pembeli.",
            category: "Return",
            keywords: "return pengembalian barang refund kembali",
        },
        {
            question: "Cara mendaftar akun baru?",
            answer:   "Klik \"Daftar\" di halaman utama, isi form dengan email, password, dan data diri. Verifikasi email Anda untuk mengaktifkan akun.",
            category: "Account",
            keywords: "daftar register akun baru signup",
        },
        {
            question: "Lupa username atau email login?",
            answer:   "Hubungi customer service dengan menyertakan nomor telepon yang terdaftar untuk bantuan recovery akun.",
            category: "Account",
            keywords: "lupa username email login recovery akun",
        },
        {
            question: "Promo dan diskon apa saja yang tersedia?",
            answer:   "Cek halaman \"Promo\" untuk melihat penawaran terkini. Subscribe newsletter untuk mendapat info promo eksklusif.",
            category: "Promotion",
            keywords: "promo diskon penawaran newsletter voucher",
        },
    }

    insertSQL := `INSERT INTO faqs (question, answer, category, keywords) VALUES (?, ?, ?, ?)`
    
    for i, data := range sampleData {
        _, err = db.Exec(insertSQL, data.question, data.answer, data.category, data.keywords)
        if err != nil {
            log.Printf("❌ Failed to insert data %d: %v", i+1, err)
        } else {
            log.Printf("✅ Inserted: %s", data.question)
        }
    }

    log.Printf("🎉 Seeder completed! Inserted %d FAQ records.", len(sampleData))
}