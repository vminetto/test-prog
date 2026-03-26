package dto

type CreateRequest struct {
	Title       string  `json:"title" binding:"required,max=200"`
	Description string  `json:"description" binding:"max=5000"`
	Company     string  `json:"company" binding:"required,max=200"`
	Location    string  `json:"location" binding:"max=200"`
	Salary      float64 `json:"salary"`
}
