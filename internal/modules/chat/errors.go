package chat

import "errors"

var (
	ErrChatNotFound     = errors.New("chat not found")
	ErrChatAlreadyExist = errors.New("chat already exist")
)
