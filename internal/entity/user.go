package entity

import (
	"time"

	"gorm.io/gorm"
)

// User represents user account
type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Nama         string         `gorm:"size:255;not null" json:"nama"`
	KataSandi    string         `gorm:"size:255;not null" json:"-"`
	Notelp       string         `gorm:"size:15;unique;not null" json:"notelp"`
	TanggalLahir time.Time      `json:"tanggal_lahir"`
	JenisKelamin string         `gorm:"size:1" json:"jenis_kelamin"` // L/P
	Tentang      string         `gorm:"type:text" json:"tentang"`
	Pekerjaan    string         `gorm:"size:100" json:"pekerjaan"`
	Email        string         `gorm:"size:100;unique;not null" json:"email"`
	IDProvinsi   string         `gorm:"size:100" json:"id_provinsi"`
	IDKota       string         `gorm:"size:100" json:"id_kota"`
	IsAdmin      bool           `gorm:"default:false" json:"is_admin"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
	
	Toko         *Toko          `gorm:"foreignKey:IDUser" json:"toko,omitempty"`
	Alamat       []Alamat       `gorm:"foreignKey:IDUser" json:"alamat,omitempty"`
}

// Toko represents store
type Toko struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	NamaToko  string         `gorm:"size:255;not null" json:"nama_toko"`
	UrlFoto   string         `gorm:"size:255" json:"url_foto"`
	IDUser    uint           `gorm:"not null;unique" json:"id_user"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	
	User      User           `gorm:"foreignKey:IDUser" json:"user,omitempty"`
	Products  []Product      `gorm:"foreignKey:IDToko" json:"products,omitempty"`
}

// Alamat represents address
type Alamat struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	IDUser       uint           `gorm:"not null" json:"id_user"`
	JudulAlamat  string         `gorm:"size:255;not null" json:"judul_alamat"`
	NamaPenerima string         `gorm:"size:255;not null" json:"nama_penerima"`
	Notelp       string         `gorm:"size:15;not null" json:"notelp"`
	DetailAlamat string         `gorm:"type:text;not null" json:"detail_alamat"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
	
	User         User           `gorm:"foreignKey:IDUser" json:"user,omitempty"`
}

// Category represents product category
type Category struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	NamaCategory string         `gorm:"size:255;not null;unique" json:"nama_category"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
	
	Products     []Product      `gorm:"foreignKey:IDCategory" json:"products,omitempty"`
}

// Product represents product
type Product struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	NamaProduk   string         `gorm:"size:255;not null" json:"nama_produk"`
	Slug         string         `gorm:"size:255;unique;not null" json:"slug"`
	HargaReseller string        `gorm:"size:255;not null" json:"harga_reseller"`
	HargaKonsumen string        `gorm:"size:255;not null" json:"harga_konsumen"`
	Stok         int            `gorm:"not null" json:"stok"`
	Deskripsi    string         `gorm:"type:text" json:"deskripsi"`
	IDToko       uint           `gorm:"not null" json:"id_toko"`
	IDCategory   uint           `gorm:"not null" json:"id_category"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
	
	Toko         Toko           `gorm:"foreignKey:IDToko" json:"toko,omitempty"`
	Category     Category       `gorm:"foreignKey:IDCategory" json:"category,omitempty"`
	Photos       []FotoProduct  `gorm:"foreignKey:IDProduct" json:"photos,omitempty"`
}

// FotoProduct represents product photos
type FotoProduct struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	IDProduct uint           `gorm:"not null" json:"id_product"`
	Url       string         `gorm:"size:255;not null" json:"url"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	
	Product   Product        `gorm:"foreignKey:IDProduct" json:"product,omitempty"`
}

// Trx represents transaction
type Trx struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	IDUser        uint           `gorm:"not null" json:"id_user"`
	AlamatKirim   uint           `gorm:"not null" json:"alamat_kirim"`
	HargaTotal    int            `gorm:"not null" json:"harga_total"`
	KodeInvoice   string         `gorm:"size:255;unique;not null" json:"kode_invoice"`
	MethodBayar   string         `gorm:"size:255;not null" json:"method_bayar"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	
	User          User           `gorm:"foreignKey:IDUser" json:"user,omitempty"`
	Alamat        Alamat         `gorm:"foreignKey:AlamatKirim" json:"alamat,omitempty"`
	DetailTrx     []DetailTrx    `gorm:"foreignKey:IDTrx" json:"detail_trx,omitempty"`
}

// DetailTrx represents transaction details
type DetailTrx struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	IDTrx       uint           `gorm:"not null" json:"id_trx"`
	IDLogProduct uint          `gorm:"not null" json:"id_log_product"`
	IDToko      uint           `gorm:"not null" json:"id_toko"`
	Kuantitas   int            `gorm:"not null" json:"kuantitas"`
	HargaTotal  int            `gorm:"not null" json:"harga_total"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	
	Trx         Trx            `gorm:"foreignKey:IDTrx" json:"trx,omitempty"`
	LogProduct  LogProduct     `gorm:"foreignKey:IDLogProduct" json:"log_product,omitempty"`
	Toko        Toko           `gorm:"foreignKey:IDToko" json:"toko,omitempty"`
}

// LogProduct represents product snapshot at transaction time
type LogProduct struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	IDProduct     uint           `gorm:"not null" json:"id_product"`
	NamaProduk    string         `gorm:"size:255;not null" json:"nama_produk"`
	Slug          string         `gorm:"size:255;not null" json:"slug"`
	HargaReseller string         `gorm:"size:255;not null" json:"harga_reseller"`
	HargaKonsumen string         `gorm:"size:255;not null" json:"harga_konsumen"`
	Deskripsi     string         `gorm:"type:text" json:"deskripsi"`
	IDToko        uint           `gorm:"not null" json:"id_toko"`
	IDCategory    uint           `gorm:"not null" json:"id_category"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	
	Product       Product        `gorm:"foreignKey:IDProduct" json:"product,omitempty"`
	Toko          Toko           `gorm:"foreignKey:IDToko" json:"toko,omitempty"`
	Category      Category       `gorm:"foreignKey:IDCategory" json:"category,omitempty"`
}