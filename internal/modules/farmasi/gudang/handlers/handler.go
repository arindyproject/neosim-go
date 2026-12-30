package handlers

import (
	"neosim_go/config"
	"neosim_go/internal/modules/farmasi/gudang/contracts"
)

// FarmasiGudangHandler adalah satu-satunya struct handler untuk sub-module ini.
// Item baru (mode add-item) TIDAK membuat handler baru — method HTTP-nya
// ditempelkan langsung ke struct ini di file terpisah (mis. handlers/tag_handler.go),
// dengan nama method bersuffix nama item (ListTag, CreateTag, dst) agar tidak
// bentrok dengan method CRUD entitas utama (ListGudang, CreateGudang, dst).
type FarmasiGudangHandler struct {
	service contracts.Service
	cfg     *config.Config
}

// NewFarmasiGudangHandler membuat instance handler baru
func NewFarmasiGudangHandler(service contracts.Service, cfg *config.Config) *FarmasiGudangHandler {
	return &FarmasiGudangHandler{service: service, cfg: cfg}
}
