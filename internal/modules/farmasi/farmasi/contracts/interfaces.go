package contracts

// Repository defines database operations.
// Method utama Farmasi didefinisikan di farmasi_interfaces.go.
// Item tambahan (mode add-item) di-embed otomatis lewat marker di bawah.
type Repository interface {
	FarmasiRepository
	// GEN:ITEM_REPOSITORY_INTERFACE
}

// Service defines business logic operations.
// Method utama Farmasi didefinisikan di farmasi_interfaces.go.
// Item tambahan (mode add-item) di-embed otomatis lewat marker di bawah.
type Service interface {
	FarmasiService
	// GEN:ITEM_SERVICE_INTERFACE
}
