package health

type InfoResponse struct {
	Status string `json:"status" example:"UP"`
	Commit string `json:"commit" example:"2acec66"`
	Uptime string `json:"uptime" example:"12.666100458s"`
}

func NewInfoResponse(status, commit, uptime string) *InfoResponse {
	return &InfoResponse{
		Status: status,
		Commit: commit,
		Uptime: uptime,
	}
}
