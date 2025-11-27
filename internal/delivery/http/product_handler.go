package http

import (
	"evermos-api/internal/usecase"
	"evermos-api/pkg/middleware"
	"evermos-api/pkg/response"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// KategoriHandler
type KategoriHandler struct {
	kategoriUsecase usecase.KategoriUsecase
}

func NewKategoriHandler(r *gin.Engine, kategoriUsecase usecase.KategoriUsecase) {
	handler := &KategoriHandler{kategoriUsecase: kategoriUsecase}

	kategori := r.Group("/category")
	{
		kategori.GET("", handler.GetAllKategoris)
		kategori.GET("/:id", handler.GetKategoriByID)
	}

	// Admin only routes
	adminKategori := r.Group("/category")
	adminKategori.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
	{
		adminKategori.POST("", handler.CreateKategori)
		adminKategori.PUT("/:id", handler.UpdateKategori)
		adminKategori.DELETE("/:id", handler.DeleteKategori)
	}
}

func (h *KategoriHandler) CreateKategori(c *gin.Context) {
	var req usecase.CreateKategoriRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	kategori, err := h.kategoriUsecase.CreateKategori(req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Kategori berhasil ditambahkan", kategori)
}

func (h *KategoriHandler) GetAllKategoris(c *gin.Context) {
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

	kategoris, total, err := h.kategoriUsecase.GetAllKategoris(limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessWithPagination(c, http.StatusOK, "Berhasil mendapatkan daftar kategori", kategoris, page, limit, int(total))
}

func (h *KategoriHandler) GetKategoriByID(c *gin.Context) {
	id := c.Param("id")
	var kategoriID uint
	fmt.Sscanf(id, "%d", &kategoriID)

	kategori, err := h.kategoriUsecase.GetKategoriByID(kategoriID)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mendapatkan kategori", kategori)
}

func (h *KategoriHandler) UpdateKategori(c *gin.Context) {
	id := c.Param("id")
	var kategoriID uint
	fmt.Sscanf(id, "%d", &kategoriID)

	var req usecase.CreateKategoriRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	kategori, err := h.kategoriUsecase.UpdateKategori(kategoriID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Kategori berhasil diupdate", kategori)
}

func (h *KategoriHandler) DeleteKategori(c *gin.Context) {
	id := c.Param("id")
	var kategoriID uint
	fmt.Sscanf(id, "%d", &kategoriID)

	if err := h.kategoriUsecase.DeleteKategori(kategoriID); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Kategori berhasil dihapus", nil)
}

// ProductHandler
type ProductHandler struct {
	productUsecase usecase.ProductUsecase
}

func NewProductHandler(r *gin.Engine, productUsecase usecase.ProductUsecase) {
	handler := &ProductHandler{productUsecase: productUsecase}

	product := r.Group("/product")
	{
		product.GET("", handler.GetAllProducts)
		product.GET("/:id", handler.GetProductByID)
	}

	myProduct := r.Group("/product")
	myProduct.Use(middleware.AuthMiddleware())
	{
		myProduct.POST("", handler.CreateProduct)
		myProduct.PUT("/:id", handler.UpdateProduct)
		myProduct.DELETE("/:id", handler.DeleteProduct)
	}
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	userID := c.GetUint("userID")

	var req usecase.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	product, err := h.productUsecase.CreateProduct(userID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Produk berhasil ditambahkan", product)
}

func (h *ProductHandler) GetAllProducts(c *gin.Context) {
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

	// Filters
	filters := make(map[string]interface{})
	if nama := c.Query("nama_produk"); nama != "" {
		filters["nama_produk"] = nama
	}
	if categoryID := c.Query("id_category"); categoryID != "" {
		var catID uint
		fmt.Sscanf(categoryID, "%d", &catID)
		filters["id_category"] = catID
	}
	if tokoID := c.Query("id_toko"); tokoID != "" {
		var tID uint
		fmt.Sscanf(tokoID, "%d", &tID)
		filters["id_toko"] = tID
	}

	products, total, err := h.productUsecase.GetAllProducts(limit, offset, filters)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessWithPagination(c, http.StatusOK, "Berhasil mendapatkan daftar produk", products, page, limit, int(total))
}

func (h *ProductHandler) GetProductByID(c *gin.Context) {
	id := c.Param("id")
	var productID uint
	fmt.Sscanf(id, "%d", &productID)

	product, err := h.productUsecase.GetProductByID(productID)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mendapatkan produk", product)
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	userID := c.GetUint("userID")
	id := c.Param("id")
	var productID uint
	fmt.Sscanf(id, "%d", &productID)

	var req usecase.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	product, err := h.productUsecase.UpdateProduct(productID, userID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Produk berhasil diupdate", product)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	userID := c.GetUint("userID")
	id := c.Param("id")
	var productID uint
	fmt.Sscanf(id, "%d", &productID)

	if err := h.productUsecase.DeleteProduct(productID, userID); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Produk berhasil dihapus", nil)
}

// TransaksiHandler
type TransaksiHandler struct {
	trxUsecase usecase.TransaksiUsecase
}

func NewTransaksiHandler(r *gin.Engine, trxUsecase usecase.TransaksiUsecase) {
	handler := &TransaksiHandler{trxUsecase: trxUsecase}

	trx := r.Group("/trx")
	trx.Use(middleware.AuthMiddleware())
	{
		trx.POST("", handler.CreateTransaksi)
		trx.GET("", handler.GetMyTransaksis)
		trx.GET("/:id", handler.GetTransaksiByID)
	}
}

func (h *TransaksiHandler) CreateTransaksi(c *gin.Context) {
	userID := c.GetUint("userID")

	var req usecase.CreateTransaksiRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	trx, err := h.trxUsecase.CreateTransaksi(userID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Transaksi berhasil dibuat", trx)
}

func (h *TransaksiHandler) GetMyTransaksis(c *gin.Context) {
	userID := c.GetUint("userID")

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

	trxs, total, err := h.trxUsecase.GetMyTransaksis(userID, limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.SuccessWithPagination(c, http.StatusOK, "Berhasil mendapatkan daftar transaksi", trxs, page, limit, int(total))
}

func (h *TransaksiHandler) GetTransaksiByID(c *gin.Context) {
	userID := c.GetUint("userID")
	id := c.Param("id")
	var trxID uint
	fmt.Sscanf(id, "%d", &trxID)

	trx, err := h.trxUsecase.GetTransaksiByID(trxID, userID)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mendapatkan transaksi", trx)
}