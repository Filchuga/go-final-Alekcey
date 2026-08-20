package api

import (
	"encoding/json"
	"log"
	"net/http"
)

func sendJSONError(w http.ResponseWriter, message string, status int) {
	_ = status

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	var finalMessage string

	if status == http.StatusInternalServerError {
		log.Printf("[CRITICAL ERROR] %s", finalMessage)
		finalMessage = "Внутренняя ошибка сервера"
	}

	response := struct {
		Error string `json:"error"`
	}{
		Error: message,
	}

	json.NewEncoder(w).Encode(response)
}

func TaskDispatcher(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTaskHandler(w, r)

	case http.MethodPost:
		addTaskHandler(w, r)

	case http.MethodPut:
		editTaskHandler(w, r)

	case http.MethodDelete:
		DeleteTaskHandler(w, r)

	default:
		sendJSONError(w, "Метод не разрешен", http.StatusMethodNotAllowed)
	}
}

func InitApi(mux *http.ServeMux) {
	mux.HandleFunc("/api/nextdate", nextDateHandler)

	mux.HandleFunc("/api/task", TaskDispatcher)

	mux.HandleFunc("/api/task/done", taskDoneHandler)

	mux.HandleFunc("/api/tasks", getTasksHandler)

	fileServer := http.FileServer(http.Dir("web"))
	mux.Handle("/", http.StripPrefix("/", fileServer))
}
