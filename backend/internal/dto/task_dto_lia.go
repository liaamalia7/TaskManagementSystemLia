package dto

type CreateTaskRequest struct {
	CategoryID  *int64  `json:"category_id"`
	Title       string  `json:"title" binding:"required,min=2,max=200"`
	Description *string `json:"description"`
	Priority    string  `json:"priority" binding:"omitempty,oneof=LOW MEDIUM HIGH"`
	Status      string  `json:"status" binding:"omitempty,oneof=TODO IN_PROGRESS DONE"`
	DueDate     *string `json:"due_date"`
}

type UpdateTaskRequest struct {
	CategoryID  *int64  `json:"category_id"`
	Title       string  `json:"title" binding:"required,min=2,max=200"`
	Description *string `json:"description"`
	Priority    string  `json:"priority" binding:"required,oneof=LOW MEDIUM HIGH"`
	Status      string  `json:"status" binding:"required,oneof=TODO IN_PROGRESS DONE"`
	DueDate     *string `json:"due_date"`
}

type UpdateTaskStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=TODO IN_PROGRESS DONE"`
}