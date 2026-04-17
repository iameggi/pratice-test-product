package request

type CreateTypeProductRequest struct {
	Name        string `json:"name" validate:"required,min=3,max=100"`
	Description string `json:"description" validate:"min=5,max=255"`
}

type UpdateTypeProductRequest struct {
	Name        string `json:"name" validate:"required,min=3,max=100"`
	Description string `json:"description" validate:"min=5,max=255"`
}
