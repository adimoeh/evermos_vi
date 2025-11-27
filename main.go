package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"evermos-api/internal/delivery/http"
	"evermos-api/internal/entity"
	"evermos-api/internal/repository"
	"evermos-api/internal/usecase"
	"evermos-api/pkg/middleware"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Database connection
	dsn := os.Getenv("DB_USER") + ":" + os.Getenv("DB_PASSWORD") + "@tcp(" + 
		os.Getenv("DB_HOST") + ":" + os.Getenv("DB_PORT") + ")/" + 
		os.Getenv("DB_NAME") + "?charset=utf8mb4&parseTime=True&loc=Local"
	
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate
	// db.AutoMigrate(&entity.User{}, &entity.Toko{}, &entity.Alamat{}, ...)
// Auto migrate
db.AutoMigrate(
    &entity.User{}, 
    &entity.Toko{}, 
    &entity.Alamat{},
    &entity.Category{}, 
    &entity.Product{}, 
    &entity.FotoProduct{},
    &entity.Trx{}, 
    &entity.DetailTrx{}, 
    &entity.LogProduct{},
)
	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	tokoRepo := repository.NewTokoRepository(db)
	alamatRepo := repository.NewAlamatRepository(db)
	kategoriRepo := repository.NewKategoriRepository(db)
	productRepo := repository.NewProductRepository(db)
	trxRepo := repository.NewTransaksiRepository(db)

	// Initialize usecases
	authUsecase := usecase.NewAuthUsecase(userRepo, tokoRepo)
	userUsecase := usecase.NewUserUsecase(userRepo)
	tokoUsecase := usecase.NewTokoUsecase(tokoRepo)
	alamatUsecase := usecase.NewAlamatUsecase(alamatRepo)
	kategoriUsecase := usecase.NewKategoriUsecase(kategoriRepo)
	productUsecase := usecase.NewProductUsecase(productRepo, tokoRepo)
	trxUsecase := usecase.NewTransaksiUsecase(trxRepo, productRepo)

	// Initialize Gin router
	r := gin.Default()

	// Middleware
	r.Use(middleware.CORS())

	// Initialize handlers
	http.NewAuthHandler(r, authUsecase)
	http.NewUserHandler(r, userUsecase)
	http.NewTokoHandler(r, tokoUsecase)
	http.NewAlamatHandler(r, alamatUsecase)
	http.NewKategoriHandler(r, kategoriUsecase)
	http.NewProductHandler(r, productUsecase)
	http.NewTransaksiHandler(r, trxUsecase)
	http.NewUploadHandler(r)


	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	log.Printf("Server running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}