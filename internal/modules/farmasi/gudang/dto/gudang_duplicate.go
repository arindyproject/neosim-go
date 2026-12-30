package dto

type DuplicateCriteria struct {
	Code, Name, SatusehatLocationID string
}

type DuplicateMatch struct {
	Field    string `json:"field"`
	Value    string `json:"value"`
	Blocking bool   `json:"blocking"`
	ID       int64  `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	IsAktif  bool   `json:"is_aktif"`
}

type DuplicateGudangError struct{ Matches []DuplicateMatch }

func (e *DuplicateGudangError) Error() string { return "Data Gudang sudah ada" }
