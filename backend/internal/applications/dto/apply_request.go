package dto

type ApplyRequest struct {
	CoverLetter string `json:"cover_letter" binding:"max=3000"`
}
