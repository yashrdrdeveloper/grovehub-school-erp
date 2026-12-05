package capability

import "grovehub/libs/core/request"

type RegisterRequest struct {
	request.Request
	RequestBody RegisterInput
}

type RegisterResponse struct {
	Registered int `json:"registered"`
}
