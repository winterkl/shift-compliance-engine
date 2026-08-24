package paginate

import "math"

const (
	defaultPage  = 1
	defaultLimit = 20
	maxLimit     = 250
)

type Pagination struct {
	Limit int `json:"limit"`
	Page  int `json:"page"`
	Total int `json:"total"`
}

func Paginate[T any](p *Pagination, data []T) []T {

	if p == nil {
		return data
	}

	count := len(data)

	// вычисляем количество страниц
	p.Total = int(math.Ceil(float64(count) / float64(p.Limit)))

	start := (p.Page - 1) * p.Limit
	if start >= count {
		return []T{}
	}

	end := start + p.Limit
	if end > count {
		end = count
	}

	return data[start:end]
}

func New(page, limit int) *Pagination {

	// Параметры по-умолчанию
	pagination := &Pagination{
		Page:  defaultPage,
		Limit: defaultLimit,
	}

	// Переопределяем номер страницы на пользовательский
	if page > 0 {
		pagination.Page = page
	}
	// Переопределяем лимит на пользовательский
	if limit > 0 {
		pagination.Limit = limit
	}

	return pagination
}

func (p *Pagination) Validate() error {

	if p == nil {
		return nil
	}

	// Проверяем лимит
	if p.Limit > maxLimit {
		return LimitExceeded{
			Current: p.Limit,
			Max:     maxLimit,
		}
	}
	return nil
}
