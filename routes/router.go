package routes

import (
	"net/http"
	"task-manager/controllers"
	"task-manager/utils"

	"github.com/gorilla/mux"
)

func SetupRoutes() *mux.Router {
	router := mux.NewRouter()

	router.HandleFunc("/signup", controllers.SignupHandler).Methods("POST")
	router.HandleFunc("/login", controllers.LoginHandler).Methods("GET")
	router.Handle("/create-task", utils.JWTAuthMiddleware(http.HandlerFunc(controllers.CreateTaskHandler))).Methods("POST")
	router.Handle("/task-list", utils.JWTAuthMiddleware(http.HandlerFunc(controllers.TaskListHandler))).Methods("GET")
	router.Handle("/task-list/{id}",utils.JWTAuthMiddleware(http.HandlerFunc(controllers.TaskListHandler))).Methods("GET")
	router.Handle("/update-task/{id}",utils.JWTAuthMiddleware(http.HandlerFunc(controllers.UpdateTaskHandler))).Methods("PUT")
	router.Handle("/delete-task/{id}", utils.JWTAuthMiddleware(http.HandlerFunc(controllers.DeleteTaskHandler))).Methods("POST")
	return router
}
