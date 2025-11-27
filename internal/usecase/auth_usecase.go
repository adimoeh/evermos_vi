package usecase

import (
	"errors"
	"evermos-api/internal/entity"
	"evermos-api/internal/repository"
	"evermos-api/pkg/helper"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	Nama         string    `json:"nama" binding:"required"`
	KataSandi    string    `json:"kata_sandi" binding:"required,min=6"`
	Notelp       string    `json:"notelp" binding:"required"`
	TanggalLahir time.Time `json:"tanggal_lahir" binding:"required"`
	Tentang      string    `json:"tentang"`
	Pekerjaan    string    `json:"pekerjaan"`
	Email        string    `json:"email" binding:"required,email"`
	IDProvinsi   string    `json:"id_provinsi"`
	IDKota       string    `json:"id_kota"`
}

type LoginRequest struct {
	Email     string `json:"email" binding:"required,email"`
	KataSandi string `json:"kata_sandi" binding:"required"`
}

type AuthResponse struct {
	User  *entity.User `json:"user"`
	Token string       `json:"token"`
}

type AuthUsecase interface {
	Register(req RegisterRequest) (*AuthResponse, error)
	Login(req LoginRequest) (*AuthResponse, error)
}

type authUsecase struct {
	userRepo repository.UserRepository
	tokoRepo repository.TokoRepository
}

func NewAuthUsecase(userRepo repository.UserRepository, tokoRepo repository.TokoRepository) AuthUsecase {
	return &authUsecase{
		userRepo: userRepo,
		tokoRepo: tokoRepo,
	}
}

func (u *authUsecase) Register(req RegisterRequest) (*AuthResponse, error) {
	// Check if email already exists
	existingUser, _ := u.userRepo.FindByEmail(req.Email)
	if existingUser != nil {
		return nil, errors.New("email sudah terdaftar")
	}

	// Check if notelp already exists
	existingNotelp, _ := u.userRepo.FindByNotelp(req.Notelp)
	if existingNotelp != nil {
		return nil, errors.New("nomor telepon sudah terdaftar")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.KataSandi), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &entity.User{
		Nama:         req.Nama,
		KataSandi:    string(hashedPassword),
		Notelp:       req.Notelp,
		TanggalLahir: req.TanggalLahir,
		Tentang:      req.Tentang,
		Pekerjaan:    req.Pekerjaan,
		Email:        req.Email,
		IDProvinsi:   req.IDProvinsi,
		IDKota:       req.IDKota,
		IsAdmin:      false,
	}

	if err := u.userRepo.Create(user); err != nil {
		return nil, err
	}

	// Auto create toko
	toko := &entity.Toko{
		NamaToko: req.Nama + " Store",
		IDUser:   user.ID,
	}

	if err := u.tokoRepo.Create(toko); err != nil {
		return nil, err
	}

	// Generate JWT token
	token, err := helper.GenerateToken(user.ID, user.IsAdmin)
	if err != nil {
		return nil, err
	}

	user.KataSandi = "" // Don't return password
	return &AuthResponse{
		User:  user,
		Token: token,
	}, nil
}

func (u *authUsecase) Login(req LoginRequest) (*AuthResponse, error) {
	// Find user by email
	user, err := u.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("email atau password salah")
	}

	// Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(user.KataSandi), []byte(req.KataSandi)); err != nil {
		return nil, errors.New("email atau password salah")
	}

	// Generate JWT token
	token, err := helper.GenerateToken(user.ID, user.IsAdmin)
	if err != nil {
		return nil, err
	}

	user.KataSandi = "" // Don't return password
	return &AuthResponse{
		User:  user,
		Token: token,
	}, nil
}

// UserUsecase
type UpdateUserRequest struct {
	Nama         string    `json:"nama"`
	Notelp       string    `json:"notelp"`
	TanggalLahir time.Time `json:"tanggal_lahir"`
	Tentang      string    `json:"tentang"`
	Pekerjaan    string    `json:"pekerjaan"`
	Email        string    `json:"email"`
	IDProvinsi   string    `json:"id_provinsi"`
	IDKota       string    `json:"id_kota"`
}

type UserUsecase interface {
	GetMyProfile(userID uint) (*entity.User, error)
	UpdateMyProfile(userID uint, req UpdateUserRequest) (*entity.User, error)
}

type userUsecase struct {
	userRepo repository.UserRepository
}

func NewUserUsecase(userRepo repository.UserRepository) UserUsecase {
	return &userUsecase{userRepo: userRepo}
}

func (u *userUsecase) GetMyProfile(userID uint) (*entity.User, error) {
	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user tidak ditemukan")
	}
	user.KataSandi = ""
	return user, nil
}

func (u *userUsecase) UpdateMyProfile(userID uint, req UpdateUserRequest) (*entity.User, error) {
	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user tidak ditemukan")
	}

	// Check email uniqueness if changed
	if req.Email != "" && req.Email != user.Email {
		existingUser, _ := u.userRepo.FindByEmail(req.Email)
		if existingUser != nil && existingUser.ID != userID {
			return nil, errors.New("email sudah digunakan")
		}
		user.Email = req.Email
	}

	// Check notelp uniqueness if changed
	if req.Notelp != "" && req.Notelp != user.Notelp {
		existingUser, _ := u.userRepo.FindByNotelp(req.Notelp)
		if existingUser != nil && existingUser.ID != userID {
			return nil, errors.New("nomor telepon sudah digunakan")
		}
		user.Notelp = req.Notelp
	}

	// Update fields
	if req.Nama != "" {
		user.Nama = req.Nama
	}
	if !req.TanggalLahir.IsZero() {
		user.TanggalLahir = req.TanggalLahir
	}
	if req.Tentang != "" {
		user.Tentang = req.Tentang
	}
	if req.Pekerjaan != "" {
		user.Pekerjaan = req.Pekerjaan
	}
	if req.IDProvinsi != "" {
		user.IDProvinsi = req.IDProvinsi
	}
	if req.IDKota != "" {
		user.IDKota = req.IDKota
	}

	if err := u.userRepo.Update(user); err != nil {
		return nil, err
	}

	user.KataSandi = ""
	return user, nil
}