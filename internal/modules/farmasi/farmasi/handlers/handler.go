package handlers

import (
	"neosim_go/config"
	"neosim_go/internal/modules/farmasi/farmasi/contracts"
)

// FarmasiHandler adalah satu-satunya struct handler untuk sub-module ini.
// Item baru (mode add-item) TIDAK membuat handler baru — method HTTP-nya
// ditempelkan langsung ke struct ini di file terpisah (mis. handlers/tag_handler.go),
// dengan nama method bersuffix nama item (ListTag, CreateTag, dst) agar tidak
// bentrok dengan method CRUD entitas utama (ListFarmasi, CreateFarmasi, dst).
type FarmasiHandler struct {
	service contracts.Service
	cfg     *config.Config
}

// NewFarmasiHandler membuat instance handler baru
func NewFarmasiHandler(service contracts.Service, cfg *config.Config) *FarmasiHandler {
	return &FarmasiHandler{service: service, cfg: cfg}
}
