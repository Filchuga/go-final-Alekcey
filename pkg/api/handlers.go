package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Filchuga/go-final-Alekcey/pkg/db"
)

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	nowParam := r.URL.Query().Get("now")
	dateParam := r.URL.Query().Get("date")
	repeatParam := r.URL.Query().Get("repeat")

	now := time.Now()

	if nowParam != "" {
		var err error
		now, err = time.Parse(dateFormat, nowParam)
		if err != nil {
			http.Error(w, "Неправильный 'now' формат даты, ожидается YYYYMMDD", http.StatusBadRequest)
			return
		}
	}

	nextDateStr, err := nextDate(now, dateParam, repeatParam)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(nextDateStr))
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendJSONError(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	var req db.Task
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSONError(w, "Неправильный формат JSON", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Title) == "" {
		sendJSONError(w, "Необходимо указать заголовок", http.StatusBadRequest)
		return
	}

	now := time.Now().Local()
	todayStr := now.Format(dateFormat)
	finalDateStr := todayStr

	if req.Date != "" {
		_, err := time.Parse(dateFormat, req.Date)
		if err != nil {
			sendJSONError(w, "Неверный формат даты. Используйте YYYYMMDD", http.StatusBadRequest)
			return
		}
		finalDateStr = req.Date
	}

	if finalDateStr < todayStr {
		finalDateStr = todayStr

		if req.Repeat != "" {
			nextDate, err := nextDate(now, req.Date, req.Repeat)
			if err != nil {
				sendJSONError(w, "Неверное правило повторения: "+err.Error(), http.StatusBadRequest)
				return
			}
			finalDateStr = nextDate
		}
	}

	id, err := db.AddTask(finalDateStr, strings.TrimSpace(req.Title), req.Comment, req.Repeat)
	if err != nil {
		sendJSONError(w, "Ошибка при сохранении задачи: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"id": strconv.FormatInt(id, 10)})
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")

	if strings.TrimSpace(idStr) == "" {
		sendJSONError(w, "Параметр «id» обязателен.", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(idStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			sendJSONError(w, "Задача не найдена", http.StatusBadRequest)
			return
		}
		sendJSONError(w, "Ошибка при обращении к БД: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := struct {
		ID      int64  `json:"id,string"`
		Date    string `json:"date"`
		Title   string `json:"title"`
		Comment string `json:"comment"`
		Repeat  string `json:"repeat"`
	}{
		ID:      task.ID,
		Date:    task.Date,
		Title:   task.Title,
		Comment: task.Comment,
		Repeat:  task.Repeat,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] Не удалось закодировать ответ на задачу: %v", err)
	}
}

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func getTasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendJSONError(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")
	search = strings.TrimSpace(search)

	tasks, err := db.Search(50, search)
	if err != nil {
		sendJSONError(w, "Внутренняя ошибка сервера: "+err.Error(), http.StatusInternalServerError)
		return
	}

	jsonTasks := make([]map[string]string, 0)
	for _, t := range tasks {
		taskMap := map[string]string{
			"id":      strconv.FormatInt(t.ID, 10),
			"date":    t.Date,
			"title":   t.Title,
			"comment": t.Comment,
			"repeat":  t.Repeat,
		}
		jsonTasks = append(jsonTasks, taskMap)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	response := map[string]any{
		"tasks": jsonTasks,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] Не удалось кодировать список задач: %v", err)
	}
}

func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		sendJSONError(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID      string `json:"id"`
		Date    string `json:"date"`
		Title   string `json:"title"`
		Comment string `json:"comment"`
		Repeat  string `json:"repeat"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSONError(w, "Некорректная структура JSON", http.StatusBadRequest)
		return
	}

	req.ID = strings.TrimSpace(req.ID)
	if req.ID == "" {
		sendJSONError(w, "Неверный или отсутствующий идентификатор задачи", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil || id <= 0 {
		sendJSONError(w, "Неверный формат идентификатора задачи", http.StatusBadRequest)
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		sendJSONError(w, "Необходимо указать заголовок", http.StatusBadRequest)
		return
	}

	now := time.Now()
	todayStr := now.Format(dateFormat)

	if req.Date != "" {
		_, err := time.Parse(dateFormat, req.Date)
		if err != nil {
			sendJSONError(w, "Неверный формат даты, ожидается YYYYMMDD", http.StatusBadRequest)
			return
		}

		if req.Date < todayStr {
			req.Date = todayStr

			if req.Repeat != "" {
				next, err := nextDate(now, req.Date, req.Repeat)
				if err != nil {
					sendJSONError(w, "Недопустимое правило повторения: "+err.Error(), http.StatusBadRequest)
					return
				}
				req.Date = next
			}
		}
	}

	if req.Date == "" {
		req.Date = todayStr
	}

	queryUpdate := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	result, err := db.DB.Exec(queryUpdate, req.Date, req.Title, req.Comment, req.Repeat, id)
	if err != nil {
		sendJSONError(w, "Ошибка обновления базы данных: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		sendJSONError(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	if rowsAffected == 0 {
		sendJSONError(w, "Задача не найдена", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("{}"))
}

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendJSONError(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if strings.TrimSpace(idStr) == "" {
		sendJSONError(w, "Параметр «id» обязателен.", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(idStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			sendJSONError(w, "Задача не найдена", http.StatusBadRequest)
			return
		}
		sendJSONError(w, "Ошибка при обращении к БД: "+err.Error(), http.StatusInternalServerError)
		return
	}

	repeatRule := strings.TrimSpace(task.Repeat)

	if repeatRule == "" {
		err = db.DeleteTask(idStr)
		if err != nil {
			sendJSONError(w, "Не удалось удалить задачу: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("{}"))
		return
	}

	now := time.Now()
	todayStr := now.Format("20060102")

	if task.Date >= todayStr {
		taskTime, err := time.Parse("20060102", task.Date)
		if err == nil {
			now = taskTime
		}
	}

	nextD, err := nextDate(now, task.Date, repeatRule)
	if err != nil {
		sendJSONError(w, "Не удалось рассчитать следующую дату: "+err.Error(), http.StatusBadRequest)
		return
	}

	if nextD == task.Date {
		taskTime, _ := time.Parse("20060102", task.Date)
		nextD, _ = nextDate(taskTime.AddDate(0, 0, 1), task.Date, repeatRule)
	}

	err = db.UpdateDate(nextD, idStr)
	if err != nil {
		sendJSONError(w, "Не удалось обновить дату задачи: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("{}"))
}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		sendJSONError(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if strings.TrimSpace(idStr) == "" {
		sendJSONError(w, "Параметр «id» обязателен.", http.StatusBadRequest)
		return
	}

	err := db.DeleteTask(idStr)
	if err != nil {
		sendJSONError(w, "Задача не найдена", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("{}"))
}
