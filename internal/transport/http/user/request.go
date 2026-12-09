package user

import "github.com/notweuz/tegami-server/internal/modules/user"

type PatchRequest struct {
	Username *string `json:"username" binding:"omitempty,min=3,max=20" example:"new_username"`
}

func (p PatchRequest) ToUpdateData() user.UpdateData {
	return user.UpdateData{
		Username: p.Username,
	}
}
