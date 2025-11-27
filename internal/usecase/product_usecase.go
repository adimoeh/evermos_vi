package usecase

import (
	"errors"
	"evermos-api/internal/entity"
	"evermos-api/internal/repository"
	"evermos-api/pkg/helper"
	"fmt"
	"time"
)

// TokoUsecase
type UpdateTokoRequest struct {
	NamaToko string `json:"nama_toko"`
	UrlFoto  string `json:"url_foto"`
}

type TokoUsecase interface {
	GetMyToko(userID uint) (*entity.Toko, error)
	UpdateMyToko(userID uint, req UpdateTokoRequest) (*entity.Toko, error)
	GetAllTokos(limit, offset int, nama string) ([]entity.Toko, int64, error)
	GetTokoByID(id uint) (*entity.Toko, error)
}

type tokoUsecase struct {
	tokoRepo repository.TokoRepository
	
}

func NewTokoUsecase(tokoRepo repository.TokoRepository) TokoUsecase {
	return &tokoUsecase{tokoRepo: tokoRepo}
}

func (u *tokoUsecase) GetMyToko(userID uint) (*entity.Toko, error) {
	return u.tokoRepo.FindByUserID(userID)
}

func (u *tokoUsecase) UpdateMyToko(userID uint, req UpdateTokoRequest) (*entity.Toko, error) {
	toko, err := u.tokoRepo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("toko tidak ditemukan")
	}

	if req.NamaToko != "" {
		toko.NamaToko = req.NamaToko
	}
	if req.UrlFoto != "" {
		toko.UrlFoto = req.UrlFoto
	}

	if err := u.tokoRepo.Update(toko); err != nil {
		return nil, err
	}

	return toko, nil
}

func (u *tokoUsecase) GetAllTokos(limit, offset int, nama string) ([]entity.Toko, int64, error) {
	return u.tokoRepo.GetAll(limit, offset, nama)
}

func (u *tokoUsecase) GetTokoByID(id uint) (*entity.Toko, error) {
	return u.tokoRepo.FindByID(id)
}

// AlamatUsecase
type CreateAlamatRequest struct {
	JudulAlamat  string `json:"judul_alamat" binding:"required"`
	NamaPenerima string `json:"nama_penerima" binding:"required"`
	Notelp       string `json:"notelp" binding:"required"`
	DetailAlamat string `json:"detail_alamat" binding:"required"`
}

type AlamatUsecase interface {
	CreateAlamat(userID uint, req CreateAlamatRequest) (*entity.Alamat, error)
	GetMyAlamats(userID uint, limit, offset int) ([]entity.Alamat, int64, error)
	GetAlamatByID(id, userID uint) (*entity.Alamat, error)
	UpdateAlamat(id, userID uint, req CreateAlamatRequest) (*entity.Alamat, error)
	DeleteAlamat(id, userID uint) error
}

type alamatUsecase struct {
	alamatRepo repository.AlamatRepository
}

func NewAlamatUsecase(alamatRepo repository.AlamatRepository) AlamatUsecase {
	return &alamatUsecase{alamatRepo: alamatRepo}
}

func (u *alamatUsecase) CreateAlamat(userID uint, req CreateAlamatRequest) (*entity.Alamat, error) {
	alamat := &entity.Alamat{
		IDUser:       userID,
		JudulAlamat:  req.JudulAlamat,
		NamaPenerima: req.NamaPenerima,
		Notelp:       req.Notelp,
		DetailAlamat: req.DetailAlamat,
	}

	if err := u.alamatRepo.Create(alamat); err != nil {
		return nil, err
	}

	return alamat, nil
}

func (u *alamatUsecase) GetMyAlamats(userID uint, limit, offset int) ([]entity.Alamat, int64, error) {
	return u.alamatRepo.FindByUserID(userID, limit, offset)
}

func (u *alamatUsecase) GetAlamatByID(id, userID uint) (*entity.Alamat, error) {
	alamat, err := u.alamatRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("alamat tidak ditemukan")
	}

	if alamat.IDUser != userID {
		return nil, errors.New("unauthorized")
	}

	return alamat, nil
}

func (u *alamatUsecase) UpdateAlamat(id, userID uint, req CreateAlamatRequest) (*entity.Alamat, error) {
	alamat, err := u.alamatRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("alamat tidak ditemukan")
	}

	if alamat.IDUser != userID {
		return nil, errors.New("unauthorized")
	}

	alamat.JudulAlamat = req.JudulAlamat
	alamat.NamaPenerima = req.NamaPenerima
	alamat.Notelp = req.Notelp
	alamat.DetailAlamat = req.DetailAlamat

	if err := u.alamatRepo.Update(alamat); err != nil {
		return nil, err
	}

	return alamat, nil
}

func (u *alamatUsecase) DeleteAlamat(id, userID uint) error {
	alamat, err := u.alamatRepo.FindByID(id)
	if err != nil {
		return errors.New("alamat tidak ditemukan")
	}

	if alamat.IDUser != userID {
		return errors.New("unauthorized")
	}

	return u.alamatRepo.Delete(id)
}

// KategoriUsecase
type CreateKategoriRequest struct {
	NamaCategory string `json:"nama_category" binding:"required"`
}

type KategoriUsecase interface {
	CreateKategori(req CreateKategoriRequest) (*entity.Category, error)
	GetAllKategoris(limit, offset int) ([]entity.Category, int64, error)
	GetKategoriByID(id uint) (*entity.Category, error)
	UpdateKategori(id uint, req CreateKategoriRequest) (*entity.Category, error)
	DeleteKategori(id uint) error
}

type kategoriUsecase struct {
	kategoriRepo repository.KategoriRepository
}

func NewKategoriUsecase(kategoriRepo repository.KategoriRepository) KategoriUsecase {
	return &kategoriUsecase{kategoriRepo: kategoriRepo}
}

func (u *kategoriUsecase) CreateKategori(req CreateKategoriRequest) (*entity.Category, error) {
	kategori := &entity.Category{
		NamaCategory: req.NamaCategory,
	}

	if err := u.kategoriRepo.Create(kategori); err != nil {
		return nil, err
	}

	return kategori, nil
}

func (u *kategoriUsecase) GetAllKategoris(limit, offset int) ([]entity.Category, int64, error) {
	return u.kategoriRepo.GetAll(limit, offset)
}

func (u *kategoriUsecase) GetKategoriByID(id uint) (*entity.Category, error) {
	return u.kategoriRepo.FindByID(id)
}

func (u *kategoriUsecase) UpdateKategori(id uint, req CreateKategoriRequest) (*entity.Category, error) {
	kategori, err := u.kategoriRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("kategori tidak ditemukan")
	}

	kategori.NamaCategory = req.NamaCategory

	if err := u.kategoriRepo.Update(kategori); err != nil {
		return nil, err
	}

	return kategori, nil
}

func (u *kategoriUsecase) DeleteKategori(id uint) error {
	_, err := u.kategoriRepo.FindByID(id)
	if err != nil {
		return errors.New("kategori tidak ditemukan")
	}

	return u.kategoriRepo.Delete(id)
}

// ProductUsecase
type CreateProductRequest struct {
	NamaProduk    string   `json:"nama_produk" binding:"required"`
	HargaReseller string   `json:"harga_reseller" binding:"required"`
	HargaKonsumen string   `json:"harga_konsumen" binding:"required"`
	Stok          int      `json:"stok" binding:"required"`
	Deskripsi     string   `json:"deskripsi"`
	IDCategory    uint     `json:"id_category" binding:"required"`
	Photos        []string `json:"photos"`
}

type ProductUsecase interface {
	CreateProduct(userID uint, req CreateProductRequest) (*entity.Product, error)
	GetAllProducts(limit, offset int, filters map[string]interface{}) ([]entity.Product, int64, error)
	GetProductByID(id uint) (*entity.Product, error)
	UpdateProduct(id, userID uint, req CreateProductRequest) (*entity.Product, error)
	DeleteProduct(id, userID uint) error
}

type productUsecase struct {
	productRepo repository.ProductRepository
	tokoRepo    repository.TokoRepository
}

func NewProductUsecase(productRepo repository.ProductRepository, tokoRepo repository.TokoRepository) ProductUsecase {
	return &productUsecase{productRepo: productRepo,
	tokoRepo:    tokoRepo,}
}

func (u *productUsecase) CreateProduct(userID uint, req CreateProductRequest) (*entity.Product, error) {
	// Get user's toko
	toko, err := u.tokoRepo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("toko tidak ditemukan")
	}

	// Generate slug
	slug := helper.GenerateSlug(req.NamaProduk)

	product := &entity.Product{
		NamaProduk:    req.NamaProduk,
		Slug:          slug,
		HargaReseller: req.HargaReseller,
		HargaKonsumen: req.HargaKonsumen,
		Stok:          req.Stok,
		Deskripsi:     req.Deskripsi,
		IDToko:        toko.ID,
		IDCategory:    req.IDCategory,
	}

	if err := u.productRepo.Create(product); err != nil {
		return nil, err
	}

	// Save photos
	for _, photoURL := range req.Photos {
		photo := &entity.FotoProduct{
			IDProduct: product.ID,
			Url:       photoURL,
		}
		u.productRepo.CreatePhoto(photo)
	}

	return product, nil
}

func (u *productUsecase) GetAllProducts(limit, offset int, filters map[string]interface{}) ([]entity.Product, int64, error) {
	return u.productRepo.GetAll(limit, offset, filters)
}

func (u *productUsecase) GetProductByID(id uint) (*entity.Product, error) {
	return u.productRepo.FindByID(id)
}

func (u *productUsecase) UpdateProduct(id, userID uint, req CreateProductRequest) (*entity.Product, error) {
	product, err := u.productRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("produk tidak ditemukan")
	}

	// Check ownership
	toko, _ := u.tokoRepo.FindByUserID(userID)
	if product.IDToko != toko.ID {
		return nil, errors.New("unauthorized")
	}

	product.NamaProduk = req.NamaProduk
	product.HargaReseller = req.HargaReseller
	product.HargaKonsumen = req.HargaKonsumen
	product.Stok = req.Stok
	product.Deskripsi = req.Deskripsi
	product.IDCategory = req.IDCategory

	if err := u.productRepo.Update(product); err != nil {
		return nil, err
	}

	return product, nil
}

func (u *productUsecase) DeleteProduct(id, userID uint) error {
	product, err := u.productRepo.FindByID(id)
	if err != nil {
		return errors.New("produk tidak ditemukan")
	}

	toko, _ := u.tokoRepo.FindByUserID(userID)
	if product.IDToko != toko.ID {
		return errors.New("unauthorized")
	}

	return u.productRepo.Delete(id)
}

// TransaksiUsecase
type CreateTransaksiRequest struct {
	AlamatKirim uint                      `json:"alamat_kirim" binding:"required"`
	MethodBayar string                    `json:"method_bayar" binding:"required"`
	DetailTrx   []CreateDetailTrxRequest `json:"detail_trx" binding:"required"`
}

type CreateDetailTrxRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Kuantitas int  `json:"kuantitas" binding:"required"`
}

type TransaksiUsecase interface {
	CreateTransaksi(userID uint, req CreateTransaksiRequest) (*entity.Trx, error)
	GetMyTransaksis(userID uint, limit, offset int) ([]entity.Trx, int64, error)
	GetTransaksiByID(id, userID uint) (*entity.Trx, error)
}

type transaksiUsecase struct {
	trxRepo     repository.TransaksiRepository
	productRepo repository.ProductRepository
}

func NewTransaksiUsecase(trxRepo repository.TransaksiRepository, productRepo repository.ProductRepository) TransaksiUsecase {
	return &transaksiUsecase{
		trxRepo:     trxRepo,
		productRepo: productRepo,
	}
}

func (u *transaksiUsecase) CreateTransaksi(userID uint, req CreateTransaksiRequest) (*entity.Trx, error) {
	// Calculate total
	var totalHarga int

	// Create transaction
	kodeInvoice := fmt.Sprintf("INV-%d-%d", userID, time.Now().Unix())

	trx := &entity.Trx{
		IDUser:      userID,
		AlamatKirim: req.AlamatKirim,
		HargaTotal:  0,
		KodeInvoice: kodeInvoice,
		MethodBayar: req.MethodBayar,
	}

	if err := u.trxRepo.Create(trx); err != nil {
		return nil, err
	}

	// Process each detail
	for _, detail := range req.DetailTrx {
		product, err := u.productRepo.FindByID(detail.ProductID)
		if err != nil {
			continue
		}

		// Create log product
		logProduct := &entity.LogProduct{
			IDProduct:     product.ID,
			NamaProduk:    product.NamaProduk,
			Slug:          product.Slug,
			HargaReseller: product.HargaReseller,
			HargaKonsumen: product.HargaKonsumen,
			Deskripsi:     product.Deskripsi,
			IDToko:        product.IDToko,
			IDCategory:    product.IDCategory,
		}

		if err := u.trxRepo.CreateLogProduct(logProduct); err != nil {
			continue
		}

		// Create detail transaction
		detailTrx := &entity.DetailTrx{
			IDTrx:        trx.ID,
			IDLogProduct: logProduct.ID,
			IDToko:       product.IDToko,
			Kuantitas:    detail.Kuantitas,
			HargaTotal:   detail.Kuantitas * 10000, // Simplified calculation
		}

		if err := u.trxRepo.CreateDetail(detailTrx); err != nil {
			continue
		}

		totalHarga += detailTrx.HargaTotal

		// Update stock
		product.Stok -= detail.Kuantitas
		u.productRepo.Update(product)
	}

	// Update total harga
	trx.HargaTotal = totalHarga
	u.trxRepo.Update(trx)

	return u.trxRepo.FindByID(trx.ID)
}

func (u *transaksiUsecase) GetMyTransaksis(userID uint, limit, offset int) ([]entity.Trx, int64, error) {
	return u.trxRepo.FindByUserID(userID, limit, offset)
}

func (u *transaksiUsecase) GetTransaksiByID(id, userID uint) (*entity.Trx, error) {
	trx, err := u.trxRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("transaksi tidak ditemukan")
	}

	if trx.IDUser != userID {
		return nil, errors.New("unauthorized")
	}

	return trx, nil
}