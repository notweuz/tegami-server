package user

import "github.com/notweuz/tegami-server/internal/modules/user"

type GetAllRequest struct {
	Search string `form:"search" binding:"required,min=3,max=20"`
	Limit  int    `form:"limit,default=20" binding:"min=1,max=100"`
	Offset int    `form:"offset,default=0" binding:"min=0"`
}

func (gar GetAllRequest) ToModelQuery() user.Query {
	return user.Query{
		Search: gar.Search,
		Limit:  gar.Limit,
		Offset: gar.Offset,
	}
}
