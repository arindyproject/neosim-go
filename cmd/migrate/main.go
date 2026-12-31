package main

import (
	"flag"
	"log"

	"neosim_go/config"
	"neosim_go/internal/apps"

	// =====================================================================
	// import module di sini
	// =====================================================================

	_ "neosim_go/internal/modules/auth"
	_ "neosim_go/internal/modules/rbac"
	_ "neosim_go/internal/modules/users"

	// Master---------------------------------------------------------------
	_ "neosim_go/internal/modules/master/alamat"
	_ "neosim_go/internal/modules/master/departemen"
	_ "neosim_go/internal/modules/master/master"

	// Kepegawaian
	_ "neosim_go/internal/modules/kepegawaian/alamat"
	_ "neosim_go/internal/modules/kepegawaian/identifier"
	_ "neosim_go/internal/modules/kepegawaian/jabatan"
	_ "neosim_go/internal/modules/kepegawaian/kontak"
	_ "neosim_go/internal/modules/kepegawaian/kualifikasi"
	_ "neosim_go/internal/modules/kepegawaian/pegawai"
	_ "neosim_go/internal/modules/kepegawaian/pendidikan"

	// Menu
	_ "neosim_go/internal/modules/menu/menu"

	// Farmasi
	_ "neosim_go/internal/modules/farmasi/farmasi"
	_ "neosim_go/internal/modules/farmasi/gudang"
	_ "neosim_go/internal/modules/farmasi/obat"

	// artikel
	_ "neosim_go/internal/modules/artikel/artikel"
	_ "neosim_go/internal/modules/artikel/kategori"
	// =====================================================================
)

func main() {
	cfg := config.LoadConfig()
	env := flag.String("env", cfg.EnvCode, "Environment (DEV atau PROD)")
	migrationType := flag.String("type", "gorm", "Tipe migrasi: gorm atau sql")
	fresh := flag.Bool("fresh", false, "Drop semua tabel sebelum migrasi")
	flag.Parse()

	// Validasi environment
	if *env != "DEV" && *env != "PROD" {
		log.Fatal("❌ Environment tidak valid. Gunakan DEV atau PROD")
	}

	if *env != cfg.EnvCode {
		log.Fatalf("❌ -env=%s tidak cocok dengan APP_ENV=%s", *env, cfg.EnvCode)
	}

	// Safety guard: fresh tidak diizinkan di PROD
	if *fresh && *env == "PROD" {
		log.Fatal("❌ Fresh migration TIDAK diizinkan di environment PROD!")
	}

	log.Printf("🚀 Memulai migrasi untuk environment: %s", *env)

	// =====================================================================
	// DAFTAR MODUL YANG AKAN DIMIGRASI
	// =====================================================================
	modules := []string{
		"Auth",
		"RBAC",
		"Users",

		"Master: Alamat",
		"Master: Departemen",
		"Master: Master",

		"Kepegawaian: Identifier",
		"Kepegawaian: Pegawai",
		"Kepegawaian: Kontak",
		"Kepegawaian: Pendidikan",
		"Kepegawaian: Kualifikasi",
		"Kepegawaian: Alamat",
		"Kepegawaian: Jabatan",

		"Menu: Menu",

		"Farmasi: Farmasi",
		"Farmasi: Obat",
		"Farmasi: Gudang",

		"Artikel: Artikel",
		"Artikel: Kategori",
	}

	log.Println("📋 Daftar modul yang akan dimigrasi:")
	for i, mod := range modules {
		log.Printf("   %d. %s", i+1, mod)
	}
	// =====================================================================

	// Load config & connect DB
	db, err := cfg.ConnectDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer config.CloseDB(db)

	// Fresh: drop semua tabel terlebih dahulu
	if *fresh {
		log.Println("🗑️  Menghapus semua tabel...")
		if err := apps.DropAll(db); err != nil {
			log.Fatal("Gagal menghapus tabel:", err)
		}
		log.Println("✅ Semua tabel berhasil dihapus.")
	}

	// Jalankan migrasi sesuai tipe
	switch *migrationType {
	case "sql":
		log.Println("⚙️  Menjalankan SQL-based migrations...")
		if err := apps.MigrateAllSQL(db); err != nil {
			log.Fatal("SQL Migration gagal:", err)
		}
	default:
		log.Println("⚙️  Menjalankan GORM auto-migrations...")
		if err := apps.MigrateAll(db); err != nil {
			log.Fatal("GORM Migration gagal:", err)
		}
	}

	// Jalankan seed data
	apps.SeedAll(db)

	log.Println("✅ Semua migrasi selesai!")
}
