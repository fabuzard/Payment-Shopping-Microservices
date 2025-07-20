// dto/auth_response.go
package dto

import "auth-service/model"

type LoginResponse struct {
	User  model.User `json:"user"`
	Token string     `json:"token"`
}
