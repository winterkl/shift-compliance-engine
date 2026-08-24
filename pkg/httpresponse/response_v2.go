package httpresponse

import (
	paginate_v2 "github.com/winterkl/shift-compliance-engine/pkg/paginate"
)

type ErrorResponseV2 struct {
	Error error `json:"error"`
}

func NewErrorResponseV2(err error) *ErrorResponseV2 {
	return &ErrorResponseV2{
		Error: err,
	}
}

type ErrorResponse struct {
	Message string `json:"message"`
}

func NewErrorResponse(err error) *ErrorResponse {
	return &ErrorResponse{
		Message: err.Error(),
	}
}

type SuccessResponse struct {
	Paginate *paginate_v2.Pagination `json:"paginate,omitempty"`
	Data     interface{}             `json:"data"`
}

func NewSuccessResponse(data interface{}, paginate *paginate_v2.Pagination) *SuccessResponse {
	return &SuccessResponse{
		Data:     data,
		Paginate: paginate,
	}
}
