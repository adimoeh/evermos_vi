package repository

import (
	"evermos-api/internal/entity"
	"gorm.io/gorm"
)

// KategoriRepository
type KategoriRepository interface {
	Create(kategori *entity.Category) error
	FindByID(id uint) (*entity.Category, error)
	Update(kategori *entity.Category) error
	Delete(id uint) error
	GetAll(limit, offset int) ([]entity.Category, int64, error)
}

type kategoriRepository struct {
	db *gorm.DB
}

func NewKategoriRepository(db *gorm.DB) KategoriRepository {
	return &kategoriRepository{db}
}

func (r *kategoriRepository) Create(kategori *entity.Category) error {
	return r.db.Create(kategori).Error
}

func (r *kategoriRepository) FindByID(id uint) (*entity.Category, error) {
	var kategori entity.Category
	err := r.db.First(&kategori, id).Error
	if err != nil {
		return nil, err
	}
	return &kategori, nil
}

func (r *kategoriRepository) Update(kategori *entity.Category) error {
	return r.db.Save(kategori).Error
}

func (r *kategoriRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Category{}, id).Error
}

func (r *kategoriRepository) GetAll(limit, offset int) ([]entity.Category, int64, error) {
	var kategoris []entity.Category
	var total int64
	
	if err := r.db.Model(&entity.Category{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	err := r.db.Limit(limit).Offset(offset).Find(&kategoris).Error
	return kategoris, total, err
}

// ProductRepository
type ProductRepository interface {
	Create(product *entity.Product) error
	FindByID(id uint) (*entity.Product, error)
	FindBySlug(slug string) (*entity.Product, error)
	Update(product *entity.Product) error
	Delete(id uint) error
	GetAll(limit, offset int, filters map[string]interface{}) ([]entity.Product, int64, error)
	CreatePhoto(photo *entity.FotoProduct) error
	GetPhotosByProductID(productID uint) ([]entity.FotoProduct, error)
	DeletePhoto(id uint) error
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db}
}

func (r *productRepository) Create(product *entity.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) FindByID(id uint) (*entity.Product, error) {
	var product entity.Product
	err := r.db.Preload("Toko").Preload("Category").Preload("Photos").First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) FindBySlug(slug string) (*entity.Product, error) {
	var product entity.Product
	err := r.db.Where("slug = ?", slug).First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) Update(product *entity.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Product{}, id).Error
}

func (r *productRepository) GetAll(limit, offset int, filters map[string]interface{}) ([]entity.Product, int64, error) {
	var products []entity.Product
	var total int64
	
	query := r.db.Model(&entity.Product{})
	
	// Apply filters
	if nama, ok := filters["nama_produk"]; ok && nama != "" {
		query = query.Where("nama_produk LIKE ?", "%"+nama.(string)+"%")
	}
	
	if categoryID, ok := filters["id_category"]; ok && categoryID != nil {
		query = query.Where("id_category = ?", categoryID)
	}
	
	if tokoID, ok := filters["id_toko"]; ok && tokoID != nil {
		query = query.Where("id_toko = ?", tokoID)
	}
	
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	err := query.Preload("Toko").Preload("Category").Preload("Photos").
		Limit(limit).Offset(offset).Find(&products).Error
	return products, total, err
}

func (r *productRepository) CreatePhoto(photo *entity.FotoProduct) error {
	return r.db.Create(photo).Error
}

func (r *productRepository) GetPhotosByProductID(productID uint) ([]entity.FotoProduct, error) {
	var photos []entity.FotoProduct
	err := r.db.Where("id_product = ?", productID).Find(&photos).Error
	return photos, err
}

func (r *productRepository) DeletePhoto(id uint) error {
	return r.db.Delete(&entity.FotoProduct{}, id).Error
}

// TransaksiRepository
type TransaksiRepository interface {
	Create(trx *entity.Trx) error
	CreateDetail(detail *entity.DetailTrx) error
	CreateLogProduct(log *entity.LogProduct) error
	FindByID(id uint) (*entity.Trx, error)
	FindByUserID(userID uint, limit, offset int) ([]entity.Trx, int64, error)
	GetDetailsByTrxID(trxID uint) ([]entity.DetailTrx, error)
	Update(trx *entity.Trx) error
}

type transaksiRepository struct {
	db *gorm.DB
}

func NewTransaksiRepository(db *gorm.DB) TransaksiRepository {
	return &transaksiRepository{db}
}

func (r *transaksiRepository) Create(trx *entity.Trx) error {
	return r.db.Create(trx).Error
}

func (r *transaksiRepository) CreateDetail(detail *entity.DetailTrx) error {
	return r.db.Create(detail).Error
}

func (r *transaksiRepository) CreateLogProduct(log *entity.LogProduct) error {
	return r.db.Create(log).Error
}

func (r *transaksiRepository) FindByID(id uint) (*entity.Trx, error) {
	var trx entity.Trx
	err := r.db.Preload("User").Preload("Alamat").
		Preload("DetailTrx").Preload("DetailTrx.LogProduct").
		Preload("DetailTrx.Toko").First(&trx, id).Error
	if err != nil {
		return nil, err
	}
	return &trx, nil
}

func (r *transaksiRepository) FindByUserID(userID uint, limit, offset int) ([]entity.Trx, int64, error) {
	var trxs []entity.Trx
	var total int64
	
	query := r.db.Model(&entity.Trx{}).Where("id_user = ?", userID)
	
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	err := query.Preload("Alamat").Preload("DetailTrx").
		Limit(limit).Offset(offset).Find(&trxs).Error
	return trxs, total, err
}

func (r *transaksiRepository) GetDetailsByTrxID(trxID uint) ([]entity.DetailTrx, error) {
	var details []entity.DetailTrx
	err := r.db.Where("id_trx = ?", trxID).
		Preload("LogProduct").Preload("Toko").Find(&details).Error
	return details, err
}

func (r *transaksiRepository) Update(trx *entity.Trx) error {
	return r.db.Save(trx).Error
}