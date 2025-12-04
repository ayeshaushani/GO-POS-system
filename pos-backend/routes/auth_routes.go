 package routes

// import (
// 	"github.com/gorilla/mux"
// 	"pos-backend/controllers"
// 	"pos-backend/repository"
// 	"pos-backend/service"
// )

// func AuthRoutes(router *mux.Router, jwtSecret string) {
// 	userRepo := repository.NewUserRepositoryImpl()
// 	authService := service.NewAuthServiceImpl(userRepo, jwtSecret)
// 	authController := controllers.NewAuthController(authService)

// 	router.HandleFunc("/register", authController.Register).Methods("POST")
// 	router.HandleFunc("/login", authController.Login).Methods("POST")
// }
