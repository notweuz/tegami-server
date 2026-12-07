package auth

import "tegami-server/internal/modules/auth"

type Credentials struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=8,max=16"`
}

func (c Credentials) ToModel() auth.Credentials {
	return auth.Credentials{
		Username: c.Username,
		Password: c.Password,
	}
}