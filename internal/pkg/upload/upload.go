package upload

import (
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"evermos-mini/internal/pkg/apperror"

	"github.com/google/uuid"
)

const MaxImageSize = 2 << 20 // 2 MB

var allowedTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type Storage struct {
	dir     string // folder lokal, mis. "uploads"
	baseURL string // mis. "http://localhost:8000"
}

func NewStorage(dir, baseURL string) *Storage {
	return &Storage{dir: dir, baseURL: strings.TrimRight(baseURL, "/")}
}

// SaveImage memvalidasi lalu menyimpan gambar. Jenis file dicek dari isinya,
// bukan dari ekstensi nama file. Mengembalikan URL publik file.
func (s *Storage) SaveImage(fh *multipart.FileHeader) (string, error) {
	if fh.Size > MaxImageSize {
		return "", apperror.BadRequest("ukuran file maksimal 2 MB")
	}

	src, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	head := make([]byte, 512)
	n, _ := io.ReadFull(src, head)
	ext, ok := allowedTypes[http.DetectContentType(head[:n])]
	if !ok {
		return "", apperror.BadRequest("file harus berupa gambar jpg, png, atau webp")
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%d-%s%s", time.Now().Unix(), uuid.NewString()[:8], ext)
	dst, err := os.Create(filepath.Join(s.dir, name))
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}
	return s.baseURL + "/" + s.dir + "/" + name, nil
}

// Remove menghapus file berdasarkan URL yang pernah dikembalikan SaveImage.
// Dipakai saat foto diganti. Gagal hapus hanya dicatat karena bukan hal kritis.
func (s *Storage) Remove(url string) {
	prefix := s.baseURL + "/" + s.dir + "/"
	if !strings.HasPrefix(url, prefix) {
		return
	}
	name := filepath.Base(strings.TrimPrefix(url, prefix))
	if err := os.Remove(filepath.Join(s.dir, name)); err != nil && !os.IsNotExist(err) {
		log.Printf("[WARN] gagal menghapus file %s: %v", name, err)
	}
}
