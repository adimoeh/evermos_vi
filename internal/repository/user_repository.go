package repository

import (
	"evermos-api/internal/entity"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(user *entity.User) error
	FindByEmail(email string) (*entity.User, error)
	FindByNotelp(notelp string) (*entity.User, error)
	FindByID(id uint) (*entity.User, error)
	Update(user *entity.User) error
	GetAll(limit, offset int) ([]entity.User, int64, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db}
}

func (r *userRepository) Create(user *entity.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) FindByEmail(email string) (*entity.User, error) {
	var user entity.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByNotelp(notelp string) (*entity.User, error) {
	var user entity.User
	err := r.db.Where("notelp = ?", notelp).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByID(id uint) (*entity.User, error) {
	var user entity.User
	err := r.db.Preload("Toko").First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Update(user *entity.User) error {
	return r.db.Save(user).Error
}

func (r *userRepository) GetAll(limit, offset int) ([]entity.User, int64, error) {
	var users []entity.User
	var total int64
	
	if err := r.db.Model(&entity.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	err := r.db.Limit(limit).Offset(offset).Find(&users).Error
	return users, total, err
}

// TokoRepository
type TokoRepository interface {
	Create(toko *entity.Toko) error
	FindByID(id uint) (*entity.Toko, error)
	FindByUserID(userID uint) (*entity.Toko, error)
	Update(toko *entity.Toko) error
	GetAll(limit, offset int, nama string) ([]entity.Toko, int64, error)
}

type tokoRepository struct {
	db *gorm.DB
}

func NewTokoRepository(db *gorm.DB) TokoRepository {
	return &tokoRepository{db}
}

func (r *tokoRepository) Create(toko *entity.Toko) error {
	return r.db.Create(toko).Error
}

func (r *tokoRepository) FindByID(id uint) (*entity.Toko, error) {
	var toko entity.Toko
	err := r.db.Preload("User").First(&toko, id).Error
	if err != nil {
		return nil, err
	}
	return &toko, nil
}

func (r *tokoRepository) FindByUserID(userID uint) (*entity.Toko, error) {
	var toko entity.Toko
	err := r.db.Where("id_user = ?", userID).First(&toko).Error
	if err != nil {
		return nil, err
	}
	return &toko, nil
}

func (r *tokoRepository) Update(toko *entity.Toko) error {
	return r.db.Save(toko).Error
}

func (r *tokoRepository) GetAll(limit, offset int, nama string) ([]entity.Toko, int64, error) {
	var tokos []entity.Toko
	var total int64
	
	query := r.db.Model(&entity.Toko{})
	
	if nama != "" {
		query = query.Where("nama_toko LIKE ?", "%"+nama+"%")
	}
	
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	err := query.Preload("User").Limit(limit).Offset(offset).Find(&tokos).Error
	return tokos, total, err
}

// AlamatRepository
type AlamatRepository interface {
	Create(alamat *entity.Alamat) error
	FindByID(id uint) (*entity.Alamat, error)
	FindByUserID(userID uint, limit, offset int) ([]entity.Alamat, int64, error)
	Update(alamat *entity.Alamat) error
	Delete(id uint) error
}

type alamatRepository struct {
	db *gorm.DB
}

func NewAlamatRepository(db *gorm.DB) AlamatRepository {
	return &alamatRepository{db}
}

func (r *alamatRepository) Create(alamat *entity.Alamat) error {
	return r.db.Create(alamat).Error
}

func (r *alamatRepository) FindByID(id uint) (*entity.Alamat, error) {
	var alamat entity.Alamat
	err := r.db.First(&alamat, id).Error
	if err != nil {
		return nil, err
	}
	return &alamat, nil
}

func (r *alamatRepository) FindByUserID(userID uint, limit, offset int) ([]entity.Alamat, int64, error) {
	var alamats []entity.Alamat
	var total int64
	
	query := r.db.Model(&entity.Alamat{}).Where("id_user = ?", userID)
	
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	
	err := query.Limit(limit).Offset(offset).Find(&alamats).Error
	return alamats, total, err
}

func (r *alamatRepository) Update(alamat *entity.Alamat) error {
	return r.db.Save(alamat).Error
}

func (r *alamatRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Alamat{}, id).Error
}