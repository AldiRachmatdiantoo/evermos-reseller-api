package http

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"evermos-mini/internal/delivery/http/handler"
	"evermos-mini/internal/delivery/http/middleware"
	"evermos-mini/internal/pkg/jwt"
	"evermos-mini/internal/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Deps berisi semua dependency yang dibutuhkan route. Handler tiap modul
// ditambahkan di sini per fase.
type Deps struct {
	JWT          *jwt.Manager
	AdminChecker middleware.AdminChecker
	UploadDir    string

	Auth     *handler.AuthHandler
	User     *handler.UserHandler
	Alamat   *handler.AlamatHandler
	ProvCity *handler.ProvCityHandler
	Toko     *handler.TokoHandler
	Category *handler.CategoryHandler
	Produk   *handler.ProdukHandler
	Trx      *handler.TrxHandler
}

func NewApp(d Deps) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "Evermos Mini Project",
		BodyLimit:    12 << 20, // 12 MB: maks 5 foto produk @ 2 MB + field teks
		ErrorHandler: errorHandler,
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())
	app.Get("/"+d.UploadDir+"/:name", serveUpload(d.UploadDir))

	app.Get("/", func(c *fiber.Ctx) error {
		return response.Success(c, http.StatusOK, "API berjalan", nil)
	})

	// Postman collection resmi memakai {{local}} = localhost:8000/api/v1.
	// Route yang sama juga dipasang tanpa prefix agar cocok dengan kode repo
	// referensi (localhost:8080/auth/login).
	registerRoutes(app.Group("/api/v1"), d)
	registerRoutes(app, d)

	app.Use(func(c *fiber.Ctx) error {
		return response.Fail(c, http.StatusNotFound, "Not Found", "endpoint tidak ditemukan")
	})
	return app
}

// registerRoutes akan diisi bertahap: auth, user, toko, category, product, trx, provcity.
func registerRoutes(r fiber.Router, d Deps) {
	auth := middleware.Auth(d.JWT)

	authGroup := r.Group("/auth")
	authGroup.Post("/register", d.Auth.Register)
	authGroup.Post("/login", d.Auth.Login)

	user := r.Group("/user", auth)
	user.Get("/", d.User.GetProfile)
	user.Put("/", d.User.UpdateProfile)
	user.Get("/alamat", d.Alamat.List)
	user.Get("/alamat/:id", d.Alamat.Get)
	user.Post("/alamat", d.Alamat.Create)
	user.Put("/alamat/:id", d.Alamat.Update)
	user.Delete("/alamat/:id", d.Alamat.Delete)

	toko := r.Group("/toko", auth)
	toko.Get("/my", d.Toko.GetMine) // harus sebelum /:id_toko
	toko.Get("/", d.Toko.List)
	toko.Get("/:id_toko", d.Toko.Get)
	toko.Put("/:id_toko", d.Toko.Update)

	// Kategori: baca publik, tulis hanya admin (is_admin dicek ke DB).
	admin := []fiber.Handler{auth, middleware.AdminOnly(d.AdminChecker)}
	cat := r.Group("/category")
	cat.Get("/", d.Category.List)
	cat.Get("/:id", d.Category.Get)
	cat.Post("/", append(admin, d.Category.Create)...)
	cat.Put("/:id", append(admin, d.Category.Update)...)
	cat.Delete("/:id", append(admin, d.Category.Delete)...)

	// Produk: baca publik, tulis hanya pemilik toko (dicek di usecase).
	product := r.Group("/product")
	product.Get("/", d.Produk.List)
	product.Get("/:id", d.Produk.Get)
	product.Post("/", auth, d.Produk.Create)
	product.Put("/:id", auth, d.Produk.Update)
	product.Delete("/:id", auth, d.Produk.Delete)

	trx := r.Group("/trx", auth)
	trx.Get("/", d.Trx.List)
	trx.Get("/:id", d.Trx.Get)
	trx.Post("/", d.Trx.Create)

	prov := r.Group("/provcity")
	prov.Get("/listprovincies", d.ProvCity.ListProvinces)
	prov.Get("/listcities/:prov_id", d.ProvCity.ListCities)
	prov.Get("/detailprovince/:prov_id", d.ProvCity.DetailProvince)
	prov.Get("/detailcity/:city_id", d.ProvCity.DetailCity)
}

var uploadName = regexp.MustCompile(`^[0-9]+-[0-9a-f]{8}\.(jpg|png|webp)$`)

// serveUpload menyajikan file hasil upload. Tidak memakai app.Static karena
// cache-nya menahan file tetap terbuka, sehingga di Windows foto lama tidak
// bisa dihapus saat diganti. File dibaca lalu langsung ditutup (maks 2 MB).
func serveUpload(dir string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		name := c.Params("name")
		if !uploadName.MatchString(name) {
			return response.Fail(c, http.StatusNotFound, "Not Found", "file tidak ditemukan")
		}
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return response.Fail(c, http.StatusNotFound, "Not Found", "file tidak ditemukan")
		}
		c.Type(filepath.Ext(name))
		c.Set(fiber.HeaderCacheControl, "public, max-age=86400")
		return c.Send(b)
	}
}

func errorHandler(c *fiber.Ctx, err error) error {
	code := http.StatusInternalServerError
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
	}
	if code == http.StatusInternalServerError {
		return response.FromError(c, "Internal Server Error", err)
	}
	return response.Fail(c, code, http.StatusText(code), err.Error())
}
