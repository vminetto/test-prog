package dto

type UpdateRequest struct {
	Title       *string  `json:"title" binding:"omitempty,max=200"`
	Description *string  `json:"description" binding:"omitempty,max=5000"`
	Company     *string  `json:"company" binding:"omitempty,max=200"`
	Location    *string  `json:"location" binding:"omitempty,max=200"`
	Salary      *float64 `json:"salary" binding:"omitempty,min=0"`
	Status      *string  `json:"status" binding:"omitempty,oneof=open closed"`
}
