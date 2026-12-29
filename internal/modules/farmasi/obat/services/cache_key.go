package services

import (
	"fmt"
)

// ─── Cache Key ───────────────────────────────────────────────────────────────
func cacheKeyObatGolonganSelectList(search string) string {
	return fmt.Sprintf("%ssearch%s", cachePrefixObatGolonganSelectList, search)
}

func cacheKeyObatJenisSelectList(search string) string {
	return fmt.Sprintf("%ssearch%s", cachePrefixObatJenisSelectList, search)
}

func cacheKeyObatKategoriSelectList(search string) string {
	return fmt.Sprintf("%ssearch%s", cachePrefixObatKategoriSelectList, search)
}

func cacheKeyObatSatuanSelectList(search string) string {
	return fmt.Sprintf("%ssearch%s", cachePrefixObatSatuanSelectList, search)
}

func cacheKeyObatSelectList(search string) string {
	return fmt.Sprintf("%ssearch%s", cachePrefixObatSelectList, search)
}

// ─── Cache Prefix Constants ──────────────────────────────────────────────────
// Digunakan untuk InvalidateList agar konsisten dan tidak typo
const (
	cachePrefixObatGolonganSelectList = "farmasi:obat:golongan:selectlist:"
	cachePrefixObatJenisSelectList    = "farmasi:obat:jenis:selectlist:"
	cachePrefixObatKategoriSelectList = "farmasi:obat:kategori:selectlist:"
	cachePrefixObatSatuanSelectList   = "farmasi:obat:satuan:selectlist:"
	cachePrefixObatSelectList         = "farmasi:obat:selectlist:"
)
