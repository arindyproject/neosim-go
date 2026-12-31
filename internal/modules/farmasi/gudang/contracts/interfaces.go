package contracts

// Repository defines database operations.
// Method utama FarmasiGudang didefinisikan di gudang_interfaces.go.
// Item tambahan (mode add-item) di-embed otomatis lewat marker di bawah.
type Repository interface {
	FarmasiGudangRepository
	LogRepository
	MemberRepository
	RakRepository
	MasterSupplierRepository
	MasterTipePembayaranRepository
	MasterSumberDanaRepository
	SuratPesananRepository
	SuratPesananItemRepository
	StokRepository
	StokKartuRepository
	PenerimaanRepository
	PenerimaanItemRepository
	MutasiRepository
	MutasiItemRepository
	ReturRepository
	ReturItemRepository
	StokOpnameRepository
	StokOpnameItemRepository
	PemusnahanRepository
	PemusnahanItemRepository
	// GEN:ITEM_REPOSITORY_INTERFACE
}

// Service defines business logic operations.
// Method utama FarmasiGudang didefinisikan di gudang_interfaces.go.
// Item tambahan (mode add-item) di-embed otomatis lewat marker di bawah.
type Service interface {
	FarmasiGudangService
	LogService
	MemberService
	RakService
	MasterSupplierService
	MasterTipePembayaranService
	MasterSumberDanaService
	SuratPesananService
	SuratPesananItemService
	StokService
	StokKartuService
	PenerimaanService
	PenerimaanItemService
	MutasiService
	MutasiItemService
	ReturService
	ReturItemService
	StokOpnameService
	StokOpnameItemService
	PemusnahanService
	PemusnahanItemService
	// GEN:ITEM_SERVICE_INTERFACE
}
