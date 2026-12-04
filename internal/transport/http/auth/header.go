package auth

type BearerHeader struct {
	Authorization string `header:"Authorization" binding:"required"`
}
