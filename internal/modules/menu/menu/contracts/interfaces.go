package contracts

// Repository defines database operations.
// Method utama Menu didefinisikan di menu_interfaces.go.
// Item tambahan (mode add-item) di-embed otomatis lewat marker di bawah.
type Repository interface {
	MenuRepository
	// GEN:ITEM_REPOSITORY_INTERFACE
}

// Service defines business logic operations.
// Method utama Menu didefinisikan di menu_interfaces.go.
// Item tambahan (mode add-item) di-embed otomatis lewat marker di bawah.
type Service interface {
	MenuService
	// GEN:ITEM_SERVICE_INTERFACE
}
