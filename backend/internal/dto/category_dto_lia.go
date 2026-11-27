package dto

type CategoryRequest struct {
	Name string `json:"name" binding:"required,min=2,max=80"`
}