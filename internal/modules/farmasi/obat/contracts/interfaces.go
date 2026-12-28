package contracts

// Repository defines database operations.
// Method utama FarmasiObat didefinisikan di obat_interfaces.go.
// Item tambahan (mode add-item) di-embed otomatis lewat marker di bawah.
type Repository interface {
	FarmasiObatRepository
	ObatJenisRepository
	ObatKategoriRepository
	ObatSatuanRepository
	ObatGolonganRepository
	ObatRakRepository
	ObatLogRepository
	// GEN:ITEM_REPOSITORY_INTERFACE
}

// Service defines business logic operations.
// Method utama FarmasiObat didefinisikan di obat_interfaces.go.
// Item tambahan (mode add-item) di-embed otomatis lewat marker di bawah.
type Service interface {
	FarmasiObatService
	ObatJenisService
	ObatKategoriService
	ObatSatuanService
	ObatGolonganService
	ObatRakService
	ObatLogService
	// GEN:ITEM_SERVICE_INTERFACE
}
