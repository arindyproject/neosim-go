dalam go saya,
terdapat root folder neosim-go
neosim-go/
	|- cmd/
	|	|- api/
	|	|	|- main.go
	|	|
	|	|- migrate/
	|	|	|- main.go
	|	|
	|	|- seed/
	|	|	|- main.go



## Auth
-------------------------------------------------------------------
/auth/login 

 go run /xdummy -total 100000 -batch 2000

make gen-module name=artikel;make gen-module name=artikel add=kategori;make gen-module name=artikel sub=kategori add=tag
make gen-module name=kepegawaian add=alamat;make gen-module name=kepegawaian sub=jabatan add=job_title_kategori

clear; make gen-module name=kepegawaian sub=pegawai add=status_pegawai


make gen-module name=farmasi
make gen-module name=farmasi add=obat
make gen-module name=farmasi sub=obat add=obat_jenis
make gen-module name=farmasi sub=obat add=obat_kategori
make gen-module name=farmasi sub=obat add=obat_satuan
make gen-module name=farmasi sub=obat add=obat_golongan
make gen-module name=farmasi sub=obat add=obat_rak
make gen-module name=farmasi sub=obat add=obat_log


++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++
type FarmasiObat struct {
	ID int64 `gorm:"primaryKey;autoIncrement;column:id" json:"id"`

	CreatedBy *int64         `gorm:"column:created_by" json:"created_by"`
	UpdatedBy *int64         `gorm:"column:updated_by" json:"updated_by"`
	DeletedBy *int64         `gorm:"column:deleted_by" json:"deleted_by"`
	CreatedAt time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:NOW()" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;type:timestamptz;not null;default:NOW()" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz" json:"deleted_at"`
}

sesuaikan dengan 
barcode - tidak wajib , unik mewakili hanya satu produk
Name - nama produk , wajib diisi
keterangan - tidak wajib
psikotropika - default false
support_bpjs - default false
satuan_besar - merupakan satuan besar misalkan satu kardus, ambil dari refrensi 'ObatSatuan' -table---> farmasi_obat_obat_satuans
satuan_kecil - merupakan satuan kecil misalkan satu kardus berisi banyak butir, ambil dari refrensi 'ObatSatuan' -table---> farmasi_obat_obat_satuans
pack - adalah isi dari satu kardus berisi 100 butir, default 0.0
jenis - adalah jenis obatnya, ambil dari refrensi 'ObatJenis' -table---> farmasi_obat_jeniss
golongan - adalah golongan obatnya, ambil dari refrensi 'ObatGolongan' -table---> farmasi_obat_obat_golongans
kategori - adalah kategori dari obat tapi bisa banyak kategori dari satu obat ini tidak seperti lainnya hanya satu saja, ambil dari refrensi 'ObatKategori' -table---> farmasi_obat_obat_kategoris
logs - adalah logs obat ketida ada hal di edit atau perubahan masuk log, ini dari  'ObatLog'
margin - adalah persentasi keuntungan yang diambil dari tiap produk atau obat, default 20.0%
is_aktif - default true, untuk menampilkan data obat masih digunakan atau tidak
alasan_menghapus - tidak wajib

dari yang saya ajukan beri analisa dulu apakah ada kelmahan atau apa yang harus di sesuaikan lagi
++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++