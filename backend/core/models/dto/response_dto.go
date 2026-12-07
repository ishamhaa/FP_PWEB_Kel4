package dto

type MetaRepo struct {
	Limit    int   `json:"limit"`
	Page     int   `json:"page"`
	TotalRow int64 `json:"total_row"`
	Query    any   `json:"query,omitempty"`
}

type MetaResponse struct {
	MetaRepo
	TotalPage int `json:"total_page"`
}

type SuccessResponse[T any] struct {
	Success bool          `json:"success"`
	Status  int           `json:"status"`
	Message string        `json:"message"`
	Data    T             `json:"data"`
	Meta    *MetaResponse `json:"meta"`
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	Status  int    `json:"status"`
	Message string `json:"message"`
}
