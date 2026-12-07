package handler

import (
	"mime/multipart"
	"net/http"
	"strconv"

	"evermos-mini/internal/pkg/pagination"
	"evermos-mini/internal/pkg/response"
	"evermos-mini/internal/pkg/validator"

	"github.com/gofiber/fiber/v2"
)

// Pesan standar sesuai Postman collection.
const (
	msgGetOK      = "Succeed to GET data"
	msgGetFail    = "Failed to GET data"
	msgPostOK     = "Succeed to POST data"
	msgPostFail   = "Failed to POST data"
	msgUpdateOK   = "Succeed to UPDATE data"
	msgUpdateFail = "Failed to UPDATE data"
	msgDeleteOK   = "Succeed to DELETE data"
	msgDeleteFail = "Failed to DELETE data"
)

// bindJSON mem-parsing body dan memvalidasinya. Jika gagal, response error
// sudah dikirim dan ok bernilai false.
func bindJSON(c *fiber.Ctx, dst any, failMsg string) (ok bool, err error) {
	if err := c.BodyParser(dst); err != nil {
		return false, response.Fail(c, http.StatusBadRequest, failMsg, "format body tidak valid")
	}
	if errs := validator.Struct(dst); errs != nil {
		return false, response.Fail(c, http.StatusBadRequest, failMsg, errs...)
	}
	return true, nil
}

// paramID membaca path param berupa id positif. Jika tidak valid, response
// 400 sudah dikirim dan ok bernilai false.
func paramID(c *fiber.Ctx, name, failMsg string) (id uint, ok bool, err error) {
	n, convErr := strconv.ParseUint(c.Params(name), 10, 64)
	if convErr != nil || n == 0 {
		return 0, false, response.Fail(c, http.StatusBadRequest, failMsg, name+" tidak valid")
	}
	return uint(n), true, nil
}

// pageParams membaca ?page= dan ?limit= dari query string.
func pageParams(c *fiber.Ctx) pagination.Params {
	return pagination.New(c.QueryInt("page", 1), c.QueryInt("limit", pagination.DefaultLimit))
}

// optionalFile mengembalikan file upload bila ada, nil bila field tidak dikirim.
func optionalFile(c *fiber.Ctx, field string) *multipart.FileHeader {
	fh, err := c.FormFile(field)
	if err != nil {
		return nil
	}
	return fh
}

// formFiles mengembalikan semua file pada field multipart (bisa kosong).
func formFiles(c *fiber.Ctx, field string) []*multipart.FileHeader {
	form, err := c.MultipartForm()
	if err != nil || form == nil {
		return nil
	}
	return form.File[field]
}
