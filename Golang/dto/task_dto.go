package dto

type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type TaskListRequest struct {
	Limit  int    `form:"limit"`
	Offset int    `form:"offset"`
	Title  string `form:"title"`
	Status string `form:"status"`
}

type TaskListResponse struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}
