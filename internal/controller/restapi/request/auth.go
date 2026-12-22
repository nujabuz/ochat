// Package request
package request

type SignIn struct {
	Username string `json:"username" validate:"required,min=3,max=16"`
	Password string `json:"password" validate:"required,min=8,max=32"`
}

type SignUp struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}
