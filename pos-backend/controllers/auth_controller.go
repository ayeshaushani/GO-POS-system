 package controllers

// import (
// 	"encoding/json"
// 	"net/http"
// 	"pos-backend/dto"
// 	"pos-backend/service"
// )

// type AuthController struct {
// 	authService service.AuthService
// }

// func NewAuthController(authService service.AuthService) *AuthController {
// 	return &AuthController{authService: authService}
// }

// func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
// 	var body dto.LoginDTO
// 	json.NewDecoder(r.Body).Decode(&body)

// 	msg, err := c.authService.Register(body)
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusBadRequest)
// 		return
// 	}

// 	json.NewEncoder(w).Encode(map[string]string{"message": msg})
// }

// func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
// 	var body dto.LoginDTO
// 	json.NewDecoder(r.Body).Decode(&body)

// 	token, err := c.authService.Login(body)
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusUnauthorized)
// 		return
// 	}

// 	json.NewEncoder(w).Encode(map[string]string{"token": token})
// }
