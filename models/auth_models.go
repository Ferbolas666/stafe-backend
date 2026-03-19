// models/auth_models.go
package models

type LoginRequest struct {
    Login string `json:"login" binding:"required"`
    Senha string `json:"senha" binding:"required"`
}

type LoginResponse struct {
    Token string `json:"token"`
}