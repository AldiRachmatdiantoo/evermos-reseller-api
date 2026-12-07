package domain

import "context"

// Interface repository didefinisikan di domain agar usecase tidak bergantung
// pada GORM. Implementasinya ada di package repository.
// Method ditambah per fase sesuai kebutuhan modul.

// Transactor menjalankan fn dalam satu DB transaction. Repository yang
// dipanggil dengan ctx dari fn otomatis memakai transaction tersebut.
// Jika fn mengembalikan error, semua perubahan di-rollback.
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type UserRepository interface {
	Create(ctx context.Context, u *User) error
	Update(ctx context.Context, u *User) error
	FindByID(ctx context.Context, id uint) (*User, error)
	FindByNoTelp(ctx context.Context, noTelp string) (*User, error)
	// ExistsEmail / ExistsNoTelp mengabaikan user dengan id excludeID (0 = tidak ada).
	ExistsEmail(ctx context.Context, email string, excludeID uint) (bool, error)
	ExistsNoTelp(ctx context.Context, noTelp string, excludeID uint) (bool, error)
	IsAdmin(ctx context.Context, id uint) (bool, error)
}

type TokoRepository interface {
	Create(ctx context.Context, t *Toko) error
	Update(ctx context.Context, t *Toko) error
	FindByID(ctx context.Context, id uint) (*Toko, error)
	FindByUserID(ctx context.Context, userID uint) (*Toko, error)
	// List mengembalikan toko difilter nama (opsional, LIKE) dengan offset/limit.
	List(ctx context.Context, nama string, offset, limit int) ([]Toko, error)
}

type AlamatRepository interface {
	Create(ctx context.Context, a *Alamat) error
	Update(ctx context.Context, a *Alamat) error
	Delete(ctx context.Context, a *Alamat) error
	// FindByIDAndUser hanya menemukan alamat milik userID.
	FindByIDAndUser(ctx context.Context, id, userID uint) (*Alamat, error)
	// ListByUser mengembalikan alamat milik userID, difilter judul (opsional, LIKE).
	ListByUser(ctx context.Context, userID uint, judul string) ([]Alamat, error)
}

type CategoryRepository interface {
	Create(ctx context.Context, c *Category) error
	Update(ctx context.Context, c *Category) error
	Delete(ctx context.Context, c *Category) error
	FindByID(ctx context.Context, id uint) (*Category, error)
	// List mengembalikan semua kategori, difilter nama (opsional, LIKE).
	List(ctx context.Context, search string) ([]Category, error)
}

// ProdukFilter: nilai nol berarti filter tidak dipakai.
type ProdukFilter struct {
	Nama       string
	CategoryID uint
	TokoID     uint
	MinHarga   int
	MaxHarga   int
}

type ProdukRepository interface {
	// Create menyimpan produk beserta Photos-nya.
	Create(ctx context.Context, p *Produk) error
	Update(ctx context.Context, p *Produk) error
	// ReplacePhotos menghapus semua foto lama produk lalu menyimpan yang baru.
	ReplacePhotos(ctx context.Context, produkID uint, photos []FotoProduk) error
	Delete(ctx context.Context, p *Produk) error
	// FindByID memuat Toko, Category, dan Photos.
	FindByID(ctx context.Context, id uint) (*Produk, error)
	List(ctx context.Context, f ProdukFilter, offset, limit int) ([]Produk, error)
	// FindByIDForUpdate mengunci baris produk (SELECT ... FOR UPDATE) sampai
	// transaction selesai, agar dua transaksi tidak menjual stok yang sama.
	// Harus dipanggil di dalam Transactor.WithinTx.
	FindByIDForUpdate(ctx context.Context, id uint) (*Produk, error)
	// DecrementStock mengurangi stok; gagal jika stok tidak cukup.
	DecrementStock(ctx context.Context, id uint, qty int) error
}

type LogProdukRepository interface {
	Create(ctx context.Context, l *LogProduk) error
}

type TrxRepository interface {
	Create(ctx context.Context, t *Trx) error
	CreateDetails(ctx context.Context, details []DetailTrx) error
	// FindByIDAndUser memuat Alamat dan DetailTrx (LogProduk, Toko, Category).
	FindByIDAndUser(ctx context.Context, id, userID uint) (*Trx, error)
	// ListByUser difilter kode invoice (opsional, LIKE).
	ListByUser(ctx context.Context, userID uint, search string, offset, limit int) ([]Trx, error)
}
