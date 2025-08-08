package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"task-manager/config"
	"task-manager/constants"
	"task-manager/models"
	"task-manager/utils"
)

type SignupRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	StatusCode    int         `json:"status_code"`
	StatusMessage string      `json:"status_message"`
	Token         string      `json:"token"`
	User          models.User `json:"user"`
}

func SignupHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req SignupRequest

	// Decode the JSON request body into the SignupRequest struct
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Validate the request fields
	if req.Name == "" || req.Email == "" || req.Password == "" {
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusMessage: "Name,email and password are required",
			StatusCode:    http.StatusBadRequest,
		})
		return
	}

	//Check for existing user
	var existingUser models.User
	err = config.Database.QueryRow("SELECT id FROM users WHERE email= $1", req.Email).Scan(&existingUser.Id)
	if err == nil {
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: "User aleady exists",
		})
		return
	}

	//If existing user is not found then start signup Process
	hashedPassword, pwdErr := utils.HashPassword(req.Password)

	if pwdErr != nil {
		fmt.Println("Failed to hash password ", err)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.SomethingWentWrong,
		})
		return
	}

	_, err = config.Database.Exec("INSERT INTO users(username, email, password) VALUES($1,$2,$3)", req.Name, req.Email, hashedPassword)

	if err != nil {
		fmt.Println("Error creating new user", err)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusMessage: constants.FailedToCreateUser,
			StatusCode:    0,
		})
		return
	}

	json.NewEncoder(w).Encode(models.ApiResponse{
		StatusCode:    1,
		StatusMessage: constants.SignupSuccess,
	})

}

func LoginHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req LoginRequest
	//Decode the json request Body
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		fmt.Println("Error parsing request Body ", err)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.SomethingWentWrong,
		})
		return
	}

	if req.Email == "" || req.Password == "" {
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: "Email and Password are required",
		})
		return
	}

	//Check if the user exists
	var existingUser models.User
	err = config.Database.QueryRow(`SELECT id,username,email,password FROM users WHERE email=$1`, req.Email).Scan(&existingUser.Id, &existingUser.Username, &existingUser.Email, &existingUser.Password)

	if err != nil {
		fmt.Println("User not found ", err)
		json.NewEncoder(w).Encode(
			models.ApiResponse{
				StatusCode:    0,
				StatusMessage: constants.PleaseSignup,
			})
		return

	}

	isPasswordCorrect := utils.CheckPasswordHash(req.Password, existingUser.Password)

	if !isPasswordCorrect {
		fmt.Println("Password is incorrect")
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusMessage: constants.IncorrectPassword,
			StatusCode:    0,
		})
		return
	}

	signedToken, err := utils.GenerateJWT(existingUser.Id, existingUser.Email)

	if err != nil {
		fmt.Println("Error generating jwt token")
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusMessage: constants.SomethingWentWrong,
			StatusCode:    0,
		})
		return
	}

	json.NewEncoder(w).Encode(LoginResponse{
		StatusCode:    1,
		StatusMessage: constants.LoginSuccess,
		User:          existingUser,
		Token:         signedToken,
	})

}
