package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"task-management-system/config"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak ditemukan, menggunakan environment sistem")
	}

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}
	defer db.Close()

	adminName := strings.TrimSpace(os.Getenv("ADMIN_NAME"))
	adminEmail := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
	adminPassword := os.Getenv("ADMIN_PASSWORD")

	if adminName == "" || adminEmail == "" || adminPassword == "" {
		log.Fatal("ADMIN_NAME, ADMIN_EMAIL, dan ADMIN_PASSWORD wajib diisi di .env")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var existingID int64
	err = db.QueryRowContext(ctx,
		"SELECT id FROM users WHERE email = ?",
		adminEmail,
	).Scan(&existingID)

	if err == nil {
		log.Printf("Akun admin dengan email %s sudah ada (ID: %d). Seeder dilewati.", adminEmail, existingID)
		return
	}
	if err != sql.ErrNoRows {
		log.Fatalf("Gagal memeriksa user admin: %v", err)
	}

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Gagal melakukan hash password admin: %v", err)
	}

	result, err := db.ExecContext(ctx,
		"INSERT INTO users (name, email, password, role, is_active) VALUES (?, ?, ?, 'ADMIN', 1)",
		adminName, adminEmail, string(hashedBytes),
	)
	if err != nil {
		log.Fatalf("Gagal membuat akun admin: %v", err)
	}

	insertedID, _ := result.LastInsertId()
	fmt.Printf("Berhasil membuat akun ADMIN pertama! ID: %d, Email: %s\n", insertedID, adminEmail)
}