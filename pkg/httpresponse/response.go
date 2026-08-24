package httpresponse

import "github.com/winterkl/shift-compliance-engine/pkg/utils/paginate"

type Response struct {
	Message    string               `json:"message,omitempty"`
	Pagination *paginate.Pagination `json:"paginate,omitempty"`
	Data       interface{}          `json:"data,omitempty"`
}
