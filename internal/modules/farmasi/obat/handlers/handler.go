package handlers

import (
	"neosim_go/config"
	"neosim_go/internal/modules/farmasi/obat/contracts"
)

// FarmasiObatHandler adalah satu-satunya struct handler untuk sub-module ini.
// Item baru (mode add-item) TIDAK membuat handler baru — method HTTP-nya
// ditempelkan langsung ke struct ini di file terpisah (mis. handlers/tag_handler.go),
// dengan nama method bersuffix nama item (ListTag, CreateTag, dst) agar tidak
// bentrok dengan method CRUD entitas utama (ListObat, CreateObat, dst).
type FarmasiObatHandler struct {
	service contracts.Service
	cfg     *config.Config
}

// NewFarmasiObatHandler membuat instance handler baru
func NewFarmasiObatHandler(service contracts.Service, cfg *config.Config) *FarmasiObatHandler {
	return &FarmasiObatHandler{service: service, cfg: cfg}
}
