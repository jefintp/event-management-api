package pagination

type Params struct {
	Page  int
	Limit int
}

func NewParams(page, limit int) (Params, bool) {
	if page <= 0 || limit <= 0 {
		return Params{}, false
	}

	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/limit {
		return Params{}, false
	}

	return Params{Page: page, Limit: limit}, true
}

func (p Params) Offset() int {
	return (p.Page - 1) * p.Limit
}

type Metadata struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type Result[T any] struct {
	Data       []T      `json:"data"`
	Pagination Metadata `json:"pagination"`
}

func NewResult[T any](data []T, total int, params Params) Result[T] {
	if data == nil {
		data = []T{}
	}

	totalPages := 0
	if total > 0 {
		totalPages = 1 + (total-1)/params.Limit
	}

	return Result[T]{
		Data: data,
		Pagination: Metadata{
			Page:       params.Page,
			Limit:      params.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}
}
