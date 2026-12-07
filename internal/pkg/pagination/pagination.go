package pagination

const (
	DefaultLimit = 10
	MaxLimit     = 100
)

type Params struct {
	Page  int
	Limit int
}

// New menormalkan nilai page & limit dari query string.
func New(page, limit int) Params {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}
	return Params{Page: page, Limit: limit}
}

func (p Params) Offset() int { return (p.Page - 1) * p.Limit }

// Result adalah bentuk data list sesuai Postman: {page, limit, data}.
type Result[T any] struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Data  []T `json:"data"`
}

func NewResult[T any](p Params, data []T) Result[T] {
	if data == nil {
		data = []T{}
	}
	return Result[T]{Page: p.Page, Limit: p.Limit, Data: data}
}
