package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"evermos-mini/internal/config"
	httpdelivery "evermos-mini/internal/delivery/http"
	"evermos-mini/internal/delivery/http/handler"
	"evermos-mini/internal/pkg/jwt"
	"evermos-mini/internal/pkg/upload"
	"evermos-mini/internal/pkg/wilayah"
	"evermos-mini/internal/repository"
	"evermos-mini/internal/usecase"
)

const uploadDir = "uploads"

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if err := config.Migrate(db); err != nil {
		log.Fatalf("migrasi gagal: %v", err)
	}

	// Wiring dependency: repository -> usecase -> handler.
	jwtManager := jwt.NewManager(cfg.JWTSecret, time.Duration(cfg.JWTExpireHours)*time.Hour)
	storage := upload.NewStorage(uploadDir, cfg.BaseURL)
	wilayahClient := wilayah.NewClient()

	transactor := repository.NewTransactor(db)
	userRepo := repository.NewUserRepository(db)
	tokoRepo := repository.NewTokoRepository(db)
	alamatRepo := repository.NewAlamatRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	produkRepo := repository.NewProdukRepository(db)
	logProdukRepo := repository.NewLogProdukRepository(db)
	trxRepo := repository.NewTrxRepository(db)

	userUC := usecase.NewUserUsecase(transactor, userRepo, tokoRepo, wilayahClient, jwtManager)

	app := httpdelivery.NewApp(httpdelivery.Deps{
		JWT:          jwtManager,
		AdminChecker: userRepo,
		UploadDir:    uploadDir,
		Auth:         handler.NewAuthHandler(userUC),
		User:         handler.NewUserHandler(userUC),
		Alamat:       handler.NewAlamatHandler(usecase.NewAlamatUsecase(alamatRepo)),
		ProvCity:     handler.NewProvCityHandler(wilayahClient),
		Toko:         handler.NewTokoHandler(usecase.NewTokoUsecase(tokoRepo, storage)),
		Category:     handler.NewCategoryHandler(usecase.NewCategoryUsecase(categoryRepo)),
		Produk: handler.NewProdukHandler(usecase.NewProdukUsecase(
			transactor, produkRepo, tokoRepo, categoryRepo, storage)),
		Trx: handler.NewTrxHandler(usecase.NewTrxUsecase(
			transactor, trxRepo, logProdukRepo, produkRepo, alamatRepo, tokoRepo)),
	})

	go func() {
		if err := app.Listen(":" + cfg.AppPort); err != nil {
			log.Fatalf("server berhenti: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("mematikan server...")
	_ = app.ShutdownWithTimeout(5 * time.Second)
}
