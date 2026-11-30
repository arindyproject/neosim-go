package handlers

import (
	"neosim_go/config"
	"neosim_go/internal/modules/menu/menu/contracts"
)

// MenuHandler adalah satu-satunya struct handler untuk sub-module ini.
// Item baru (mode add-item) TIDAK membuat handler baru — method HTTP-nya
// ditempelkan langsung ke struct ini di file terpisah (mis. handlers/tag_handler.go),
// dengan nama method bersuffix nama item (ListTag, CreateTag, dst) agar tidak
// bentrok dengan method CRUD entitas utama (ListMenu, CreateMenu, dst).
type MenuHandler struct {
	service contracts.Service
	cfg     *config.Config
}

// NewMenuHandler membuat instance handler baru
func NewMenuHandler(service contracts.Service, cfg *config.Config) *MenuHandler {
	return &MenuHandler{service: service, cfg: cfg}
}
