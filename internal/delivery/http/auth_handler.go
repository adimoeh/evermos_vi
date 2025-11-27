package http

import (
	"evermos-api/internal/usecase"
	"evermos-api/pkg/middleware"
	"evermos-api/pkg/response"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authUsecase usecase.AuthUsecase
}

func NewAuthHandler(r *gin.Engine, authUsecase usecase.AuthUsecase) {
	handler := &AuthHandler{authUsecase: authUsecase}

	auth := r.Group("/auth")
	{
		auth.POST("/register", handler.Register)
		auth.POST("/login", handler.Login)
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req usecase.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.authUsecase.Register(req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Registrasi berhasil", result)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req usecase.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.authUsecase.Login(req)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Login berhasil", result)
}

// UserHandler
type UserHandler struct {
	userUsecase usecase.UserUsecase
}

func NewUserHandler(r *gin.Engine, userUsecase usecase.UserUsecase) {
	handler := &UserHandler{userUsecase: userUsecase}

	user := r.Group("/user")
	user.Use(middleware.AuthMiddleware())
	{
		user.GET("/profile", handler.GetMyProfile)
		user.PUT("/profile", handler.UpdateMyProfile)
	}
}

func (h *UserHandler) GetMyProfile(c *gin.Context) {
	userID := c.GetUint("userID")

	user, err := h.userUsecase.GetMyProfile(userID)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mendapatkan profil", user)
}

func (h *UserHandler) UpdateMyProfile(c *gin.Context) {
	userID := c.GetUint("userID")

	var req usecase.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userUsecase.UpdateMyProfile(userID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Profil berhasil diupdate", user)
}

// TokoHandler
type TokoHandler struct {
	tokoUsecase usecase.TokoUsecase
}

func NewTokoHandler(r *gin.Engine, tokoUsecase usecase.TokoUsecase) {
	handler := &TokoHandler{tokoUsecase: tokoUsecase}

	toko := r.Group("/toko")
	{
		toko.GET("", handler.GetAllTokos)
		toko.GET("/:id", handler.GetTokoByID)
	}

	myToko := r.Group("/toko")
	myToko.Use(middleware.AuthMiddleware())
	{
		myToko.GET("/my", handler.GetMyToko)
		myToko.PUT("/my", handler.UpdateMyToko)
	}
}

func (h *TokoHandler) GetMyToko(c *gin.Context) {
	userID := c.GetUint("userID")

	toko, err := h.tokoUsecase.GetMyToko(userID)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mendapatkan toko", toko)
}

func (h *TokoHandler) UpdateMyToko(c *gin.Context) {
	userID := c.GetUint("userID")

	var req usecase.UpdateTokoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	toko, err := h.tokoUsecase.UpdateMyToko(userID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Toko berhasil diupdate", toko)
}

func (h *TokoHandler) GetAllTokos(c *gin.Context) {
	limit := 10
	page := 1
	offset := (page - 1) * limit

	if l := c.Query("limit"); l != "" {
		fmt.Sscanf(l, "%d", &limit)
	}
	if p := c.Query("page"); p != "" {
		fmt.Sscanf(p, "%d", &page)
		offset = (page - 1) * limit
	}

	nama := c.Query("nama")

	tokos, total, err := h.tokoUsecase.GetAllTokos(limit, offset, nama)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessWithPagination(c, http.StatusOK, "Berhasil mendapatkan daftar toko", tokos, page, limit, int(total))
}

func (h *TokoHandler) GetTokoByID(c *gin.Context) {
	var id uint
	if err := c.ShouldBindUri(&struct{ ID uint `uri:"id" binding:"required"` }{ID: id}); err != nil {
		response.Error(c, http.StatusBadRequest, "ID tidak valid")
		return
	}

	toko, err := h.tokoUsecase.GetTokoByID(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mendapatkan toko", toko)
}

// AlamatHandler
type AlamatHandler struct {
	alamatUsecase usecase.AlamatUsecase
}

func NewAlamatHandler(r *gin.Engine, alamatUsecase usecase.AlamatUsecase) {
	handler := &AlamatHandler{alamatUsecase: alamatUsecase}

	alamat := r.Group("/alamat")
	alamat.Use(middleware.AuthMiddleware())
	{
		alamat.POST("", handler.CreateAlamat)
		alamat.GET("", handler.GetMyAlamats)
		alamat.GET("/:id", handler.GetAlamatByID)
		alamat.PUT("/:id", handler.UpdateAlamat)
		alamat.DELETE("/:id", handler.DeleteAlamat)
	}
}

func (h *AlamatHandler) CreateAlamat(c *gin.Context) {
	userID := c.GetUint("userID")

	var req usecase.CreateAlamatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	alamat, err := h.alamatUsecase.CreateAlamat(userID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Alamat berhasil ditambahkan", alamat)
}

func (h *AlamatHandler) GetMyAlamats(c *gin.Context) {
	userID := c.GetUint("userID")

	limit := 10
	page := 1
	offset := (page - 1) * limit

	alamats, total, err := h.alamatUsecase.GetMyAlamats(userID, limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessWithPagination(c, http.StatusOK, "Berhasil mendapatkan daftar alamat", alamats, page, limit, int(total))
}

func (h *AlamatHandler) GetAlamatByID(c *gin.Context) {
	userID := c.GetUint("userID")
	id := c.Param("id")

	var alamatID uint
	fmt.Sscanf(id, "%d", &alamatID)

	alamat, err := h.alamatUsecase.GetAlamatByID(alamatID, userID)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mendapatkan alamat", alamat)
}

func (h *AlamatHandler) UpdateAlamat(c *gin.Context) {
	userID := c.GetUint("userID")
	id := c.Param("id")

	var alamatID uint
	fmt.Sscanf(id, "%d", &alamatID)

	var req usecase.CreateAlamatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	alamat, err := h.alamatUsecase.UpdateAlamat(alamatID, userID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Alamat berhasil diupdate", alamat)
}

func (h *AlamatHandler) DeleteAlamat(c *gin.Context) {
	userID := c.GetUint("userID")
	id := c.Param("id")

	var alamatID uint
	fmt.Sscanf(id, "%d", &alamatID)

	if err := h.alamatUsecase.DeleteAlamat(alamatID, userID); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Alamat berhasil dihapus", nil)
}