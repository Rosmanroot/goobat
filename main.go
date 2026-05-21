package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gieart87/gotoko/app"
	"github.com/gieart87/gotoko/app/controllers"
	"github.com/gieart87/gotoko/app/utils" // Pastikan import utils ini ada
	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"
)

func main() {
	// Load env
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️ .env tidak ditemukan, menggunakan environment variable bawaan.")
	}

	key := os.Getenv("SESSION_KEY")
	if key == "" {
		key = "default-session-key-for-goobat"
		log.Println("⚠️ SESSION_KEY kosong! Menggunakan default key.")
	}

	// Session store
	store := sessions.NewCookieStore([]byte(key))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}

	controllers.SetSessionStore(store, "user-session")

	// ==============================
	// 🔥 STATIC FILE UPLOADS
	// ==============================
	http.Handle("/uploads/",
		http.StripPrefix("/uploads/",
			http.FileServer(http.Dir("uploads"))))

	http.Handle("/assets/",
		http.StripPrefix("/assets/",
			http.FileServer(http.Dir("public/assets"))))

	// ==============================
	// 🧠 AUTO-SYNC AI (DITAMBAHKAN DI SINI)
	// ==============================
	// Kita inisialisasi server agar DB tersedia sebelum Sync
	server := controllers.Server{}

// Cek PORT dari environment platform (seperti Railway/Heroku/Vercel)
port := os.Getenv("PORT")
if port == "" {
	port = os.Getenv("APP_PORT")
	if port == "" {
		port = "9000"
	}
}

// 1. Bungkus konfigurasi App
appConfig := controllers.AppConfig{
    AppName: os.Getenv("APP_NAME"),
    AppEnv:  os.Getenv("APP_ENV"),
    AppPort: port,
    AppURL:  os.Getenv("APP_URL"),
}

// 2. Bungkus konfigurasi Database
dbConfig := controllers.DBConfig{
    DBHost:     os.Getenv("DB_HOST"),
    DBUser:     os.Getenv("DB_USER"),
    DBPassword: os.Getenv("DB_PASSWORD"),
    DBName:     os.Getenv("DB_NAME"),
    DBPort:     os.Getenv("DB_PORT"),
    DBDriver:   os.Getenv("DB_DRIVER"), // Pastikan di .env ada DB_DRIVER=mysql atau postgres
}

// 3. Panggil fungsi dengan struct yang benar (Garis merah akan hilang di sini)
server.Initialize(appConfig, dbConfig)

// Jalankan Sync AI
fmt.Println("🚀 Sedang sinkronisasi data ke AI Brain...")
utils.SyncAI(server.DB)
	// Jalankan aplikasi
	app.Run()
}