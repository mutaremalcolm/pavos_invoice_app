// standard JSON response shapes for/api/v1 endpoints, so handlers don't build maps by hand
package apiresponse

type Response[T any] struct {
	Data T `json:"data"`
}

type PaginatedResponse[T any] struct {
	Data []T            `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

type PaginationMeta struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

func New[T any](data T) Response[T] {
	return Response[T]{Data: data}
}

func NewPaginated[T any](data []T, page, limit, total int) PaginatedResponse[T] {
	if data == nil {
		data = []T{}
	}
	return PaginatedResponse[T]{
		Data: data,
		Meta: PaginationMeta{
			Page:  page,
			Limit: limit,
			Total: total,
		},
	}
}

// ErrorResponse is the standard envelope for every failed request
type ErrorResponse struct {
	Error APIError `json:"error"`
}

type APIError struct {
	Code      string        `json:"code"`
	Message   string        `json:"message"`
	Details   []ErrorDetail `json:"details,omitempty"`
	RequestID string        `json:"request_id"`
}

// ErrorDetail points at a specific problem, typically one invalid field
type ErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Constructor for ErrorResponse
func NewError(code, message, requestID string, details ...ErrorDetail) ErrorResponse {
	return ErrorResponse{
		Error: APIError{
			Code:      code,
			Message:   message,
			Details:   details,
			RequestID: requestID,
		},
	}
}
