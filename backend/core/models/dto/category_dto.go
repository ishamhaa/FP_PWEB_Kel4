package dto

type CategoryResponse struct {
	BaseEntityDto
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CategoryPayload struct {
	Name        string `json:"name" validate:"required,max=200"`
	Description string `json:"description" validate:"required"`
}
