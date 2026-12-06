// Program utama: membaca konfigurasi, membuka koneksi MySQL, lalu menjalankan server HTTP.
package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"

	"lc1-order-api/delivery"
	"lc1-order-api/repository"
	"lc1-order-api/usecase"
)

// env membaca environment variable, memakai nilai bawaan bila kosong.
func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// newLogger menyiapkan logrus. Bentuk dan tingkat log diatur lewat variabel lingkungan:
// LOG_FORMAT=json untuk keluaran JSON (cocok untuk server), LOG_LEVEL=debug|info|warn|error.
func newLogger() *logrus.Logger {
	log := logrus.New()
	log.SetOutput(os.Stdout)
	if env("LOG_FORMAT", "text") == "json" {
		log.SetFormatter(&logrus.JSONFormatter{})
	} else {
		log.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	}
	if level, err := logrus.ParseLevel(env("LOG_LEVEL", "info")); err == nil {
		log.SetLevel(level)
	}
	return log
}

func main() {
	// File .env hanya ada di komputer lokal.
	_ = godotenv.Load()
	log := newLogger() // dibuat setelah .env dibaca agar LOG_FORMAT dan LOG_LEVEL ikut terbaca

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		env("DB_USER", "root"), os.Getenv("DB_PASS"),
		env("DB_HOST", "localhost"), env("DB_PORT", "3306"), env("DB_NAME", "lc1_order"))

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.WithError(err).Fatal("gagal membuka koneksi database")
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.WithError(err).Fatal("gagal terhubung ke database")
	}

	// Susunan lapisan: repository -> usecase -> delivery (HTTP).
	repo := repository.NewOrderMySQL(db)
	uc := usecase.NewOrderUsecase(repo)
	router := delivery.NewRouter(uc, log)

	addr := ":" + env("PORT", "8080")
	log.WithField("addr", addr).Info("server berjalan")
	log.Fatal(router.Run(addr))
}
