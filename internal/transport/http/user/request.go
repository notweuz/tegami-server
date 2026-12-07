package user

type PatchRequest struct {
	Username *string `json:"username" binding:"omitempty,min=3,max=32" example:"new_username"`
}