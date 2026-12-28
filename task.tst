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