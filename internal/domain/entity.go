package domain

import "time"

// Entity murni untuk database. Format JSON request/response ada di package dto.

type User struct {
	ID           uint       `gorm:"primaryKey"`
	Nama         string     `gorm:"size:255;not null"`
	KataSandi    string     `gorm:"size:255;not null"`
	NoTelp       string     `gorm:"column:notelp;size:20;not null;uniqueIndex"`
	TanggalLahir *time.Time `gorm:"type:date"`
	JenisKelamin string     `gorm:"size:20"`
	Tentang      string     `gorm:"type:text"`
	Pekerjaan    string     `gorm:"size:255"`
	Email        string     `gorm:"size:255;not null;uniqueIndex"`
	IDProvinsi   string     `gorm:"column:id_provinsi;size:10"`
	IDKota       string     `gorm:"column:id_kota;size:10"`
	IsAdmin      bool       `gorm:"column:is_admin;not null;default:false"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Toko struct {
	ID        uint   `gorm:"primaryKey"`
	IDUser    uint   `gorm:"column:id_user;not null;uniqueIndex"`
	User      User   `gorm:"foreignKey:IDUser;constraint:OnDelete:CASCADE"`
	NamaToko  string `gorm:"size:255;not null"`
	URLFoto   string `gorm:"column:url_foto;size:255"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Alamat struct {
	ID           uint   `gorm:"primaryKey"`
	IDUser       uint   `gorm:"column:id_user;not null;index"`
	User         User   `gorm:"foreignKey:IDUser;constraint:OnDelete:CASCADE"`
	JudulAlamat  string `gorm:"size:255;not null"`
	NamaPenerima string `gorm:"size:255;not null"`
	NoTelp       string `gorm:"size:20;not null"`
	DetailAlamat string `gorm:"type:text;not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Category struct {
	ID           uint   `gorm:"primaryKey"`
	NamaCategory string `gorm:"size:255;not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Produk struct {
	ID            uint         `gorm:"primaryKey"`
	NamaProduk    string       `gorm:"size:255;not null"`
	Slug          string       `gorm:"size:255;not null;index"`
	HargaReseller int          `gorm:"not null"`
	HargaKonsumen int          `gorm:"not null"`
	Stok          int          `gorm:"not null;default:0"`
	Deskripsi     string       `gorm:"type:text"`
	IDToko        uint         `gorm:"column:id_toko;not null;index"`
	Toko          Toko         `gorm:"foreignKey:IDToko;constraint:OnDelete:CASCADE"`
	IDCategory    uint         `gorm:"column:id_category;not null;index"`
	Category      Category     `gorm:"foreignKey:IDCategory;constraint:OnDelete:RESTRICT"`
	Photos        []FotoProduk `gorm:"foreignKey:IDProduk;constraint:OnDelete:CASCADE"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type FotoProduk struct {
	ID        uint   `gorm:"primaryKey"`
	IDProduk  uint   `gorm:"column:id_produk;not null;index"`
	URL       string `gorm:"size:255;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// LogProduk adalah snapshot produk saat transaksi. Sengaja tanpa FK ke produk
// agar riwayat transaksi tetap ada walau produknya dihapus.
type LogProduk struct {
	ID            uint     `gorm:"primaryKey"`
	IDProduk      uint     `gorm:"column:id_produk;not null;index"`
	NamaProduk    string   `gorm:"size:255;not null"`
	Slug          string   `gorm:"size:255;not null"`
	HargaReseller int      `gorm:"not null"`
	HargaKonsumen int      `gorm:"not null"`
	Deskripsi     string   `gorm:"type:text"`
	IDToko        uint     `gorm:"column:id_toko;not null;index"`
	Toko          Toko     `gorm:"foreignKey:IDToko;constraint:OnDelete:RESTRICT"`
	IDCategory    uint     `gorm:"column:id_category;not null;index"`
	Category      Category `gorm:"foreignKey:IDCategory;constraint:OnDelete:RESTRICT"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Trx struct {
	ID               uint        `gorm:"primaryKey"`
	IDUser           uint        `gorm:"column:id_user;not null;index"`
	User             User        `gorm:"foreignKey:IDUser;constraint:OnDelete:RESTRICT"`
	AlamatPengiriman uint        `gorm:"column:alamat_pengiriman;not null;index"`
	Alamat           Alamat      `gorm:"foreignKey:AlamatPengiriman;constraint:OnDelete:RESTRICT"`
	HargaTotal       int         `gorm:"not null"`
	KodeInvoice      string      `gorm:"size:255;not null;uniqueIndex"`
	MethodBayar      string      `gorm:"size:255;not null"`
	DetailTrx        []DetailTrx `gorm:"foreignKey:IDTrx;constraint:OnDelete:CASCADE"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type DetailTrx struct {
	ID          uint      `gorm:"primaryKey"`
	IDTrx       uint      `gorm:"column:id_trx;not null;index"`
	IDLogProduk uint      `gorm:"column:id_log_produk;not null;index"`
	LogProduk   LogProduk `gorm:"foreignKey:IDLogProduk;constraint:OnDelete:RESTRICT"`
	IDToko      uint      `gorm:"column:id_toko;not null;index"`
	Toko        Toko      `gorm:"foreignKey:IDToko;constraint:OnDelete:RESTRICT"`
	Kuantitas   int       `gorm:"not null"`
	HargaTotal  int       `gorm:"not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
