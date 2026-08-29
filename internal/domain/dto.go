package domain

import (
	"strings"

	"sort"

	app_errors "github.com/winterkl/shift-compliance-engine/internal/apperrors"

	"github.com/winterkl/shift-compliance-engine/pkg/types"
)

const (
	sortingTypeASC  = "asc"
	sortingTypeDESC = "desc"
)

type EmployeeInfo struct {
	Fio   string `json:"fio,omitempty"`
	Login string `json:"login,omitempty"`
	Post  string `json:"post,omitempty"`
}

type DBRelation struct {
	Title   string
	Columns []string
}

type DBRelationOption func(*DBRelation)

func DBRelationWithColumns(columns ...string) DBRelationOption {
	return func(r *DBRelation) {
		r.Columns = columns
	}
}

func NewDBRelation(title string, opts ...DBRelationOption) DBRelation {

	rel := DBRelation{
		Title: title,
	}
	for _, opt := range opts {
		opt(&rel)
	}

	return rel
}

type Sorting struct {
	Field string
	Type  string
}

func NewSorting(field, type_ string) *Sorting {
	return &Sorting{
		Field: field,
		Type:  type_,
	}
}

func (s *Sorting) Validate() error {

	// Если пользовательская сортировка не задана
	if s == nil {
		return nil
	}

	const (
		fieldType  = "type"
		fieldField = "field"
	)

	if s.Field == "" {
		return &app_errors.IsRequired{
			Field: fieldField,
		}
	}
	if s.Type == "" {
		return &app_errors.IsRequired{
			Field: fieldType,
		}
	}

	if strings.ToLower(s.Type) != sortingTypeASC && strings.ToLower(s.Type) != sortingTypeDESC {
		return &app_errors.InvalidValue{
			Field: fieldType,
		}
	}

	return nil
}

func (s *Sorting) IsASC() bool {
	return strings.ToLower(s.Type) == sortingTypeASC
}

func (s *Sorting) IsDESC() bool {
	return strings.ToLower(s.Type) == sortingTypeASC
}

type MpIdentifierTitle map[int]string

func (mp MpIdentifierTitle) ToSelectItems() []*SelectItemDTO {

	var items = make([]*SelectItemDTO, 0, len(mp))

	for id, title := range mp {
		items = append(items, &SelectItemDTO{
			ID:    id,
			Title: title,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})

	return items

}

func (mp MpIdentifierTitle) Contains(id int) bool {
	_, ok := mp[id]
	return ok
}

type SelectItemDTO struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type SelectStringItemDTO struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type IDResponse struct {
	ID int `json:"id"`
}

type IntegerListIDDTO struct {
	ListID []int `json:"list_id" binding:"required"`
}

type PeriodDTO struct {
	Begin types.DateTime `json:"begin"`
	End   types.DateTime `json:"end"`
}
