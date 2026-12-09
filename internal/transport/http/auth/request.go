package auth

import "github.com/notweuz/tegami-server/internal/modules/auth"

type Credentials struct {
	Username string `json:"username" binding:"required,min=3,max=20" example:"john_doe"`
	Password string `json:"password" binding:"required,min=8,max=24" example:"secure_Password1234"`
}

func (c Credentials) ToModel() auth.Credentials {
	return auth.Credentials{
		Username: c.Username,
		Password: c.Password,
	}
}
