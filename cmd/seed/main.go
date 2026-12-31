package main

import (
	"flag"
	"io"
	"log"
	"os"
	"time"

	"neosim_go/config"

	// =====================================================================
	// import seeder di sini
	// =====================================================================
	// Menggunakan alias untuk membedakan kedua paket seeders

	rbacSeed "neosim_go/internal/modules/rbac/tests/seeders"
	userSeed "neosim_go/internal/modules/users/tests/seeders"

	// Master---------------------------------------------------------------
	masterAlamat "neosim_go/internal/modules/master/alamat/tests/seeders"
	masterDepartemen "neosim_go/internal/modules/master/departemen/tests/seeders"
	masterMaster "neosim_go/internal/modules/master/master/tests/seeders"

	// Kepegawaian----------------------------------------------------------
	masterKepegawaianAlamat "neosim_go/internal/modules/kepegawaian/alamat/tests/seeders"
	masterKepegawaianIdentifier "neosim_go/internal/modules/kepegawaian/identifier/tests/seeders"
	masterKepegawaianJabatan "neosim_go/internal/modules/kepegawaian/jabatan/tests/seeders"
	masterKepegawaianKontak "neosim_go/internal/modules/kepegawaian/kontak/tests/seeders"
	masterKepegawaianKualifikasi "neosim_go/internal/modules/kepegawaian/kualifikasi/tests/seeders"
	masterKepegawaianPegawai "neosim_go/internal/modules/kepegawaian/pegawai/tests/seeders"
	masterKepegawaianPendidikan "neosim_go/internal/modules/kepegawaian/pendidikan/tests/seeders"

	// Menu---------------------------------------------------------------
	masterMenu "neosim_go/internal/modules/menu/menu/tests/seeders"

	// Farmasi------------------------------------------------------------
	farmasiSeeder "neosim_go/internal/modules/farmasi/farmasi/tests/seeders"
	farmasiGudangSeeder "neosim_go/internal/modules/farmasi/gudang/tests/seeders"
	farmasiObatSeeder "neosim_go/internal/modules/farmasi/obat/tests/seeders"

	// Artikel---------------------------------------------------------------
	masterArtikel "neosim_go/internal/modules/artikel/artikel/tests/seeders"
	masterArtikelKategori "neosim_go/internal/modules/artikel/kategori/tests/seeders"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	// =====================================================================
)

// Seeder kontrak minimal yang dipakai semua *Seeder di project ini — semua
// sudah punya Run() dan Fresh(), jadi tidak perlu interface baru per modul.
type Seeder interface {
	Run() error
	Fresh() error
}

// runSeeder menjalankan satu seeder sesuai flag --fresh, dan log.Fatal kalau
// gagal — persis perilaku tiap blok if/else berulang di kode aslinya, cuma
// ditulis sekali. 'label' dipakai buat pesan log, meniru teks error asli
// per bagian (mis. "Gagal seed Pegawai:", "Gagal fresh seed Pegawai:").
var verbose bool

func runSeeder(label string, s Seeder, fresh bool) {
	start := time.Now()
	if !verbose {
		log.SetOutput(io.Discard) // sembunyikan log per data
	}

	var err error
	if fresh {
		err = s.Fresh()
	} else {
		err = s.Run()
	}
	log.SetOutput(os.Stderr)

	if err != nil {
		log.Fatalf("❌ %-45s %v", label, err)
	}
	log.Printf("✅ %-45s %s", label, time.Since(start).Round(time.Millisecond))
}

func main() {
	cfg := config.LoadConfig()
	env := flag.String("env", cfg.EnvCode, "Environment (DEV atau PROD)")
	fresh := flag.Bool("fresh", false, "Hapus semua data lalu seed ulang")
	flag.BoolVar(&verbose, "verbose", false, "Tampilkan log detail dan SQL")
	flag.Parse()

	if *env != "DEV" && *env != "PROD" {
		log.Fatal("❌ Environment tidak valid. Gunakan DEV atau PROD")
	}

	if *env != cfg.EnvCode {
		log.Fatalf("❌ -env=%s tidak cocok dengan APP_ENV=%s", *env, cfg.EnvCode)
	}

	// Safety guard: fresh seed tidak boleh di PROD
	if *fresh && *env == "PROD" {
		log.Fatal("❌ Fresh seed TIDAK diizinkan di environment PROD!")
	}

	log.Printf("🚀 Menjalankan seeder untuk environment: %s", *env)

	db, err := cfg.ConnectDB()
	if err != nil {
		log.Fatal("Gagal koneksi database:", err)
	}
	defer config.CloseDB(db)

	log.SetFlags(0) // hilangkan tanggal dan jam

	if !verbose {
		db = db.Session(&gorm.Session{Logger: logger.New(
			log.New(os.Stdout, "", 0),
			logger.Config{
				LogLevel:                  logger.Error,
				IgnoreRecordNotFoundError: true,
			},
		)})
	}

	// =====================================================================
	// Urutan di bawah ini SENGAJA dipertahankan sama persis dengan versi
	// sebelumnya — banyak seeder di sini punya dependensi FK ke seeder di
	// atasnya (mis. Position butuh PositionKategori, JobTitle butuh
	// JobTitleKategori), jadi urutan bukan sekadar kosmetik.
	// =====================================================================

	runSeeder("users", userSeed.NewUserSeeder(db), *fresh)
	runSeeder("RBAC", rbacSeed.NewRBACSeeder(db), *fresh)

	// Master-----------------------------------------------------------------
	runSeeder("master alamat", masterAlamat.NewMasterAlamatSeeder(db), *fresh)
	runSeeder("master", masterMaster.NewMasterSeeder(db), *fresh)
	runSeeder("departemen", masterDepartemen.NewMasterDepartemenSeeder(db), *fresh)

	// Kepegawaian==============================================================
	// Kepegawaian - Pegawai
	runSeeder("Pegawai - jenis", masterKepegawaianPegawai.NewJenisSeeder(db), *fresh)
	runSeeder("Pegawai - status", masterKepegawaianPegawai.NewStatusSeeder(db), *fresh)
	runSeeder("Pegawai", masterKepegawaianPegawai.NewKepegawaianPegawaiSeeder(db), *fresh)
	// Kepegawaian - Identifier
	runSeeder("Identifier Type", masterKepegawaianIdentifier.NewTipeSeeder(db), *fresh)
	runSeeder("Identifier", masterKepegawaianIdentifier.NewKepegawaianIdentifierSeeder(db), *fresh)

	// Kepegawaian - Kontak
	runSeeder("Kontak Tipe", masterKepegawaianKontak.NewTipeSeeder(db), *fresh)
	runSeeder("Kontak", masterKepegawaianKontak.NewKepegawaianKontakSeeder(db), *fresh)

	// Kepegawaian - Pendidikan
	runSeeder("jenjang pendidikan", masterKepegawaianPendidikan.NewJenjangSeeder(db), *fresh)
	runSeeder("pendidikan", masterKepegawaianPendidikan.NewKepegawaianPendidikanSeeder(db), *fresh)

	// Kepegawaian - Kualifikasi
	runSeeder("tipe kualifikasi", masterKepegawaianKualifikasi.NewTipeSeeder(db), *fresh)
	runSeeder("kualifikasi", masterKepegawaianKualifikasi.NewKepegawaianKualifikasiSeeder(db), *fresh)

	// Kepegawaian - Alamat
	runSeeder("tipe alamat", masterKepegawaianAlamat.NewTipeSeeder(db), *fresh)
	runSeeder("alamat", masterKepegawaianAlamat.NewKepegawaianAlamatSeeder(db), *fresh)

	// Kepegawaian - Jabatan (urutan mengikuti dependensi FK)
	runSeeder("jabatan - posisi - kategori", masterKepegawaianJabatan.NewPositionKategoriSeeder(db), *fresh)
	runSeeder("jabatan - posisi", masterKepegawaianJabatan.NewPositionSeeder(db), *fresh)
	runSeeder("jabatan - job title - kategori", masterKepegawaianJabatan.NewJobTitleKategoriSeeder(db), *fresh)
	runSeeder("jabatan - job title - rumpun_profesi", masterKepegawaianJabatan.NewJobTitleRumpunProfesiSeeder(db), *fresh)
	runSeeder("jabatan - job title", masterKepegawaianJabatan.NewJobTitleSeeder(db), *fresh)
	runSeeder("jabatan - spesialisasi - ketegori", masterKepegawaianJabatan.NewSpecializationKategoriSeeder(db), *fresh)
	runSeeder("jabatan - spesialisasi", masterKepegawaianJabatan.NewSpecializationSeeder(db), *fresh)
	runSeeder("jabatan", masterKepegawaianJabatan.NewKepegawaianJabatanSeeder(db), *fresh)

	// Kepegawaian==============================================================

	// Menu=====================================================================
	runSeeder("Menu", masterMenu.NewMenuSeeder(db), *fresh)
	// Menu=====================================================================

	// Farmasi==================================================================
	runSeeder("Farmasi", farmasiSeeder.NewFarmasiSeeder(db), *fresh)

	// Farmasi Obat ------------------------------------------------------------
	runSeeder("Farmasi Obat Jenis", farmasiObatSeeder.NewObatJenisSeeder(db), *fresh)
	runSeeder("Farmasi Obat Kategori", farmasiObatSeeder.NewObatKategoriSeeder(db), *fresh)
	runSeeder("Farmasi Obat Satuan", farmasiObatSeeder.NewObatSatuanSeeder(db), *fresh)
	runSeeder("Farmasi Obat Golongan", farmasiObatSeeder.NewObatGolonganSeeder(db), *fresh)
	runSeeder("Farmasi Obat", farmasiObatSeeder.NewFarmasiObatSeeder(db), *fresh)
	runSeeder("Farmasi Obat Log", farmasiObatSeeder.NewObatLogSeeder(db), *fresh)
	// Farmasi Obat ------------------------------------------------------------

	// Farmasi Gudang ----------------------------------------------------------
	runSeeder("Farmasi Gudang", farmasiGudangSeeder.NewFarmasiGudangSeeder(db), *fresh)
	runSeeder("Farmasi Gudang LOG", farmasiGudangSeeder.NewLogSeeder(db), *fresh)
	runSeeder("Farmasi Gudang Member", farmasiGudangSeeder.NewMemberSeeder(db), *fresh)
	runSeeder("Farmasi Gudang Rak", farmasiGudangSeeder.NewRakSeeder(db), *fresh)

	// Master transaksi
	runSeeder("Farmasi Gudang Supplier", farmasiGudangSeeder.NewMasterSupplierSeeder(db), *fresh)
	runSeeder("Farmasi Gudang Tipe Pembayaran", farmasiGudangSeeder.NewMasterTipePembayaranSeeder(db), *fresh)
	runSeeder("Farmasi Gudang Sumber Dana", farmasiGudangSeeder.NewMasterSumberDanaSeeder(db), *fresh)

	// Pemesanan
	runSeeder("Farmasi Gudang Surat Pesanan", farmasiGudangSeeder.NewSuratPesananSeeder(db), *fresh)
	runSeeder("Farmasi Gudang Surat Pesanan Item", farmasiGudangSeeder.NewSuratPesananItemSeeder(db), *fresh)

	// Stok
	runSeeder("Farmasi Stok", farmasiGudangSeeder.NewStokSeeder(db), *fresh)
	runSeeder("Farmasi Kartu Stok", farmasiGudangSeeder.NewStokKartuSeeder(db), *fresh)

	// Penerimaan
	runSeeder("Farmasi Penerimaan", farmasiGudangSeeder.NewPenerimaanSeeder(db), *fresh)
	runSeeder("Farmasi Penerimaan Item", farmasiGudangSeeder.NewPenerimaanItemSeeder(db), *fresh)

	// Distribusi ke depo
	runSeeder("Farmasi Mutasi", farmasiGudangSeeder.NewMutasiSeeder(db), *fresh)
	runSeeder("Farmasi Mutasi Item", farmasiGudangSeeder.NewMutasiItemSeeder(db), *fresh)

	// Retur ke supplier
	runSeeder("Farmasi Retur", farmasiGudangSeeder.NewReturSeeder(db), *fresh)
	runSeeder("Farmasi Retur Item", farmasiGudangSeeder.NewReturItemSeeder(db), *fresh)

	// Stok opname
	runSeeder("Farmasi Stok Opname", farmasiGudangSeeder.NewStokOpnameSeeder(db), *fresh)
	runSeeder("Farmasi Stok Opname Item", farmasiGudangSeeder.NewStokOpnameItemSeeder(db), *fresh)

	// Pemusnahan
	//runSeeder("Farmasi Pemusnahan", farmasiGudangSeeder.NewPemusnahanSeeder(db), *fresh)
	//runSeeder("Farmasi Pemusnahan Item", farmasiGudangSeeder.NewPemusnahanItemSeeder(db), *fresh)
	// Farmasi Gudang ----------------------------------------------------------
	// Farmasi==================================================================

	// Artikel------------------------------------------------------------------
	runSeeder("Artikel", masterArtikel.NewArtikelSeeder(db), *fresh)
	runSeeder("Artikel Kategori", masterArtikelKategori.NewArtikelKategoriSeeder(db), *fresh)
	runSeeder("Artikel Tag", masterArtikelKategori.NewTagSeeder(db), *fresh)
	// Artikel------------------------------------------------------------------

	log.Println("✅ Seeding selesai!")
}
