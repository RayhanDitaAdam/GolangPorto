package config
import (
    "log"
    "os"

    "github.com/joho/godotenv"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

var DB *gorm.DB

func ConnectWithDatabase() {
    // Load .env
    if err := godotenv.Load(); err != nil {
        log.Println("⚠️ Tidak menemukan .env, pakai environment bawaan")
    }

    dsn := os.Getenv("DATABASE_URL")
    if dsn == "" {
        log.Fatal("DATABASE_URL tidak ditemukan, cek .env atau environment!")
    }

    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("Gagal connect ke database:", err)
    }

    DB = db
    log.Println("✅ DB Connected!")
}
