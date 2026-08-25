package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"gp-13sprint/internal/db"
	"gp-13sprint/pkg/api"
)

func (s *Server) handleNextDate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, fmt.Sprintf(`{"error":"неподдерживаемый метод запроса: %v"}`, r.Method), http.StatusMethodNotAllowed)
		return
	}

	nowParam := r.URL.Query().Get("now")
	startParam := r.URL.Query().Get("date")
	repeatParam := r.URL.Query().Get("repeat")

	var (
		now = time.Now().UTC()
		err error
	)

	if nowParam != "" {
		now, err = time.Parse(api.Layout, nowParam)
		if err != nil {
			http.Error(w, `{"error":"неверный формат даты"}`, http.StatusBadRequest)
			return
		}
	}

	nextDate, err := api.NextDate(now, startParam, repeatParam)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	if _, err = w.Write([]byte(nextDate)); err != nil {
		log.Printf("failed to write next date response: %v", err)
	}
}

func (s *Server) handleTask(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.handleCreateTask(w, r)
	case http.MethodGet:
		s.handleGetTask(w, r)
	case http.MethodPut:
		s.handleUpdateTask(w, r)
	case http.MethodDelete:
		s.handleDeleteTask(w, r)
	default:
		http.Error(w, fmt.Sprintf(`{"error":"неподдерживаемый метод запроса: %v"}`, r.Method), http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&task); err != nil {
		http.Error(w, `{"error":"неверный запрос"}`, http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		http.Error(w, `{"error":"не указан заголовок"}`, http.StatusBadRequest)
		return
	}

	if len([]rune(task.Title)) > 128 {
		http.Error(w, `{"error":"заголовок слишком длинный"}`, http.StatusBadRequest)
		return
	}

	now := time.Now()
	if task.Date == "" {
		task.Date = now.Format(api.Layout)
	}

	taskDate, err := time.Parse(api.Layout, task.Date)
	if err != nil {
		http.Error(w, `{"error":"неверный формат даты"}`, http.StatusBadRequest)
		return
	}

	if taskDate.Format(api.Layout) < now.Format(api.Layout) {
		if task.Repeat != "" {
			nextDate, err := api.NextDate(now, task.Date, task.Repeat)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
				return
			}
			task.Date = nextDate
		} else {
			task.Date = now.Format(api.Layout)
		}
	}

	taskID, err := s.DB.AddTask(&task)
	if err != nil {
		http.Error(w, `{"error":"не удалось добавить задачу"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)

	response := map[string]int64{"id": taskID}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, `{"error":"не удалось сформировать ответ"}`, http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	taskID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, `{"error":"не удалось распознать идентификатор"}`, http.StatusBadRequest)
		return
	}

	taskResult, err := s.DB.GetTaskByID(taskID)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	if taskResult == nil {
		http.Error(w, `{"error":"задача не найдена"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)

	encoder := json.NewEncoder(w)
	if err := encoder.Encode(&taskResult); err != nil {
		http.Error(w, `{"error":"не удалось сформировать ответ"}`, http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&task); err != nil {
		http.Error(w, `{"error":"неверный запрос"}`, http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if task.Title == "" {
		http.Error(w, `{"error":"не указан заголовок"}`, http.StatusBadRequest)
		return
	}

	if len([]rune(task.Title)) > 128 {
		http.Error(w, `{"error":"заголовок слишком длинный"}`, http.StatusBadRequest)
		return
	}

	now := time.Now()
	if task.Date == "" {
		task.Date = now.Format(api.Layout)
	}

	taskDate, err := time.Parse(api.Layout, task.Date)
	if err != nil {
		http.Error(w, `{"error":"неверный формат даты"}`, http.StatusBadRequest)
		return
	}

	if taskDate.Format(api.Layout) < now.Format(api.Layout) {
		if task.Repeat != "" {
			nextDate, err := api.NextDate(now, task.Date, task.Repeat)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
				return
			}
			task.Date = nextDate
		} else {
			task.Date = now.Format(api.Layout)
		}
	}

	if err := s.DB.UpdateTask(&task); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, `{"error":"задача не найдена"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":"не удалось обновить задачу"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(map[string]string{}); err != nil {
		http.Error(w, `{"error":"не удалось сформировать ответ"}`, http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	taskID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, `{"error":"не удалось распознать идентификатор"}`, http.StatusBadRequest)
		return
	}

	if err := s.DB.DeleteTask(taskID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, `{"error":"задача не найдена"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":"не удалось удалить задачу"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	if err := json.NewEncoder(w).Encode(map[string]string{}); err != nil {
		http.Error(w, `{"error":"не удалось сформировать ответ"}`, http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, fmt.Sprintf(`{"error":"неподдерживаемый метод запроса: %v"}`, r.Method), http.StatusMethodNotAllowed)
		return
	}

	searchValue := r.URL.Query().Get("search")

	tasks, err := s.DB.GetTasks(searchValue)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	if len(tasks) == 0 {
		tasks = []db.Task{}
	}

	resp := map[string][]db.Task{
		"tasks": tasks,
	}
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, `{"error":"не удалось сформировать ответ"}`, http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleDoneTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, fmt.Sprintf(`{"error":"неподдерживаемый метод запроса: %v"}`, r.Method), http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	val, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, `{"error":"не удалось распознать идентификатор"}`, http.StatusBadRequest)
		return
	}

	result, err := s.DB.GetTaskByID(val)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	if result == nil {
		http.Error(w, `{"error":"задача не найдена"}`, http.StatusNotFound)
		return
	}

	err = s.DB.DoneTask(result)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	if err := json.NewEncoder(w).Encode(map[string]string{}); err != nil {
		http.Error(w, `{"error":"не удалось сформировать ответ"}`, http.StatusInternalServerError)
		return
	}
}
