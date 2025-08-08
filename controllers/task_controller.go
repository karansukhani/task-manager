package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"task-manager/config"
	"task-manager/constants"
	"task-manager/models"
	"task-manager/utils"
	"time"

	"github.com/gorilla/mux"
)

func CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userIdVal := r.Context().Value(utils.UserIDKey)
	userId, ok := userIdVal.(int)

	if !ok {
		fmt.Println("Error getting USERID FROM AUTHORIZATION")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.UnauthorizedAccess,
		})
		return
	}

	var taskReq models.Task

	err := json.NewDecoder(r.Body).Decode(&taskReq)

	if err != nil {
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.SomethingWentWrong,
		})
		return
	}
	var parsedDueDate *time.Time
	if taskReq.DueDate != nil && *taskReq.DueDate != "" {
		t, err := time.Parse("2006-01-02 15:04:05", *taskReq.DueDate)
		if err != nil {
			fmt.Println("Invalid due date format")
			json.NewEncoder(w).Encode(models.ApiResponse{
				StatusCode:    0,
				StatusMessage: constants.InvalidDateFormat,
			})
			return
		}
		parsedDueDate = &t
	}

	if taskReq.Title == "" || taskReq.Description == "" {
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.TitleAndDescriptionRequired,
		})
		return
	}

	if taskReq.Status == "" {
		taskReq.Status = "pending"
	}

	taskReq.UserId = userId

	insertQuery := `INSERT INTO tasks(user_id,title,description,status,due_date) VALUES($1,$2,$3,$4,$5);`

	_, errDB := config.Database.Exec(insertQuery, taskReq.UserId, taskReq.Title, taskReq.Description, taskReq.Status, parsedDueDate)

	if errDB != nil {
		fmt.Println("Error inserting task", errDB)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.SomethingWentWrong,
		})
		return
	}

	json.NewEncoder(w).Encode(models.ApiResponse{
		StatusCode:    1,
		StatusMessage: constants.TaskCreationSuccess,
	})
}

func TaskListHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	//Extract UserId
	userIdVal := r.Context().Value(utils.UserIDKey)
	userId := userIdVal.(int)

	// Check if an ID is present in the URL
	vars := mux.Vars(r)
	taskIDStr, idPresent := vars["id"]

	if idPresent {
		// Fetch a single task
		taskID, err := strconv.Atoi(taskIDStr)
		if err != nil {
			json.NewEncoder(w).Encode(models.ApiResponse{
				StatusMessage: "Invalid task ID",
				StatusCode:    0,
			})
			return
		}

		var task models.Task
		query := `SELECT id, title, description, status, due_date FROM tasks WHERE user_id = $1 AND id = $2;`
		err = config.Database.QueryRow(query, userId, taskID).Scan(&task.Id, &task.Title, &task.Description, &task.Status, &task.DueDate)

		if err != nil {
			if err == sql.ErrNoRows {
				json.NewEncoder(w).Encode(models.ApiResponse{
					StatusMessage: constants.TaskNotFound,
					StatusCode:    0,
				})
			} else {
				fmt.Println("Database error:", err)
				json.NewEncoder(w).Encode(models.ApiResponse{
					StatusMessage: constants.SomethingWentWrong,
					StatusCode:    0,
				})
			}
			return
		}

		task.UserId = userId
		json.NewEncoder(w).Encode(task)
		return
	}

	selectQuery := `SELECT id,title,description,status,due_date FROM tasks WHERE user_id = $1;`
	rows, err := config.Database.Query(selectQuery, userId)

	if err != nil {
		fmt.Println("Error getting Task from database ", err)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusMessage: constants.SomethingWentWrong,
			StatusCode:    0,
		})
		return
	}

	tasks := make([]models.Task, 0)
	for rows.Next() {
		var task models.Task

		err = rows.Scan(&task.Id, &task.Title, &task.Description, &task.Status, &task.DueDate)

		if err != nil {
			fmt.Println("Unable to scan row", err)
			json.NewEncoder(w).Encode(models.ApiResponse{
				StatusMessage: constants.SomethingWentWrong,
				StatusCode:    0,
			})
			return
		}
		task.UserId = userId
		tasks = append(tasks, task)
	}
	json.NewEncoder(w).Encode(tasks)
}

func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	//Extract UserId
	userIdVal := r.Context().Value(utils.UserIDKey)
	userId, ok := userIdVal.(int)

	if !ok {
		fmt.Println("Error getting USERID FROM AUTHORIZATION")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.UnauthorizedAccess,
		})
		return
	}

	//extract taskid
	idStr := mux.Vars(r)["id"]
	taskId, err := strconv.Atoi(idStr)

	if err != nil {
		fmt.Println("Error parsing task id ", err)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusMessage: constants.SomethingWentWrong,
			StatusCode:    0,
		})
		return
	}

	var updatedTask models.Task

	err = json.NewDecoder(r.Body).Decode(&updatedTask)

	if err != nil {
		fmt.Println("Error decoding request body", err)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.SomethingWentWrong,
		})
		return
	}

	selectQuery := `SELECT id FROM tasks WHERE id=$1 AND user_id=$2;`
	rows, err := config.Database.Query(selectQuery, taskId, userId)

	if err != nil {
		fmt.Println("No rows found with the given id ", err)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.TaskNotFound,
		})
		return
	}

	defer rows.Close()

	//If no rows found
	if !rows.Next() {
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.TaskNotFound,
		})
		return
	}

	var dueDate time.Time
	if updatedTask.DueDate != nil {
		dueDate, err = time.Parse("2006-01-02 15:04:05", *updatedTask.DueDate)
		if err != nil {
			fmt.Println("Invalid due date format:", err)
			json.NewEncoder(w).Encode(models.ApiResponse{
				StatusCode:    0,
				StatusMessage: "Invalid due date format. Use RFC3339 format (e.g., 2025-07-29T15:04:05Z).",
			})
			return
		}
	}

	//Now that you know that the row exists that you want to update
	updateQuery := `UPDATE tasks SET title=$1, description=$2,status=$3,due_date=$4 WHERE id=$5 AND user_id=$6;`
	_, err = config.Database.Exec(updateQuery, updatedTask.Title, updatedTask.Description, updatedTask.Status, dueDate, taskId, userId)

	if err != nil {
		fmt.Println("Error updating task ", err)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.TaskUpdateFailed,
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.ApiResponse{
		StatusCode:    1,
		StatusMessage: constants.TaskUpdateSuccess,
	})

}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	//extract user ID

	userIdVal := r.Context().Value(utils.UserIDKey)
	userId, ok := userIdVal.(int)

	//Extract taskID from url

	vars := mux.Vars(r)
	taskIdStr, exists := vars["id"]

	if !exists {
		fmt.Println("id not found")
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: "Invalid task ID",
		})
		return
	}

	taskId, erro := strconv.Atoi(taskIdStr)

	if erro != nil {
		fmt.Println("Error parsing task Id", erro)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: "Invalid task ID",
		})
		return
	}

	if !ok {
		fmt.Println("Error getting UserID from header")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.UnauthorizedAccess,
		})
		return
	}

	deleteQuery := `DELETE FROM tasks WHERE id=$1 AND user_id=$2`
	result, err := config.Database.Exec(deleteQuery, taskId, userId)

	if err != nil {
		fmt.Print("Database error", err)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.SomethingWentWrong,
		})
		return
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		fmt.Println("Error getting rows affected:", err)
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.SomethingWentWrong,
		})
		return
	}

	if rowsAffected == 0 {
		json.NewEncoder(w).Encode(models.ApiResponse{
			StatusCode:    0,
			StatusMessage: constants.TaskNotFound,
		})
		return
	}

	json.NewEncoder(w).Encode(models.ApiResponse{
		StatusCode:    1,
		StatusMessage: constants.TaskDeleteSuccess,
	})

}
