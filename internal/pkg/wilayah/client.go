package wilayah

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sync"
	"time"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/pkg/apperror"
)

const defaultBaseURL = "https://www.emsifa.com/api-wilayah-indonesia/api"

var validID = regexp.MustCompile(`^[0-9]{1,10}$`)

// Client memanggil API wilayah emsifa. Data wilayah jarang berubah,
// jadi hasil yang berhasil disimpan di memori agar tidak memanggil ulang.
type Client struct {
	baseURL string
	http    *http.Client
	cache   sync.Map // path -> []byte
}

func NewClient() *Client {
	return &Client{baseURL: defaultBaseURL, http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) ListProvinces(ctx context.Context) ([]domain.Province, error) {
	var out []domain.Province
	return out, c.get(ctx, "/provinces.json", &out)
}

func (c *Client) ListCities(ctx context.Context, provinceID string) ([]domain.City, error) {
	if !validID.MatchString(provinceID) {
		return nil, apperror.BadRequest("id provinsi tidak valid")
	}
	var out []domain.City
	return out, c.get(ctx, "/regencies/"+provinceID+".json", &out)
}

func (c *Client) GetProvince(ctx context.Context, id string) (*domain.Province, error) {
	if !validID.MatchString(id) {
		return nil, apperror.BadRequest("id provinsi tidak valid")
	}
	var out domain.Province
	if err := c.get(ctx, "/province/"+id+".json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetCity(ctx context.Context, id string) (*domain.City, error) {
	if !validID.MatchString(id) {
		return nil, apperror.BadRequest("id kota tidak valid")
	}
	var out domain.City
	if err := c.get(ctx, "/regency/"+id+".json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) get(ctx context.Context, path string, dst any) error {
	if b, ok := c.cache.Load(path); ok {
		return json.Unmarshal(b.([]byte), dst)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("gagal menghubungi API wilayah: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return apperror.NotFound("data wilayah tidak ditemukan")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API wilayah membalas status %d", resp.StatusCode)
	}

	var raw json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return fmt.Errorf("respons API wilayah tidak valid: %w", err)
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return err
	}
	c.cache.Store(path, []byte(raw))
	return nil
}
