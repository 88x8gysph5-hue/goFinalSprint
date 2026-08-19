package api

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/88x8gysph5-hue/goFinalSprint/pkg/db"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

type AddTaskResponse struct {
	ID string `json:"id"`
}

var (
	ErrEmptyId    = errors.New("id not found")
	ErrEmptyTitle = errors.New("title not found")
)

func Init(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/nextdate", nextDayHandler)
	mux.HandleFunc("/api/task", auth(taskHandler))
	mux.HandleFunc("GET /api/tasks", auth(tasksHandler))
	mux.HandleFunc("/api/task/done", auth(taskDoneHandler))
	mux.HandleFunc("/api/signin", loginHandler)
}

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: ErrEmptyId.Error()})
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: err.Error()})
			return
		} else {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}
	}
	if task.Repeat == "" {
		err := db.DeleteTask(task.ID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}
	} else {
		task.Date, err = NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}
		err = db.DoneTask(task)
		if err != nil {
			if errors.Is(err, db.ErrTaskNotFound) {
				writeJSON(w, http.StatusNotFound, ErrorResponse{Error: err.Error()})
				return
			} else {
				writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
				return
			}
		}
	}
	writeJSON(w, http.StatusOK, struct{}{})
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
	switch r.Method {
	case http.MethodPost:
		var task db.Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}
		if task.Title == "" {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: ErrEmptyTitle.Error()})
			return
		}
		if err := checkDate(&task); err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}
		id, err := db.AddTask(&task)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}
		task.ID = strconv.FormatInt(id, 10)
		writeJSON(w, http.StatusOK, AddTaskResponse{ID: task.ID})
	case http.MethodGet:
		id := r.FormValue("id")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: ErrEmptyId.Error()})
			return
		}
		task, err := db.GetTask(id)
		if err != nil {
			if errors.Is(err, db.ErrTaskNotFound) {
				writeJSON(w, http.StatusNotFound, ErrorResponse{Error: err.Error()})
				return
			} else {
				writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
				return
			}
		}
		writeJSON(w, http.StatusOK, *task)
	case http.MethodPut:
		var task db.Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}
		if task.ID == "" {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: ErrEmptyId.Error()})
			return
		}
		if task.Title == "" {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: ErrEmptyTitle.Error()})
			return
		}
		if err := checkDate(&task); err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}
		err := db.UpdateTask(&task)
		if err != nil {
			if errors.Is(err, db.ErrTaskNotFound) {
				writeJSON(w, http.StatusNotFound, ErrorResponse{Error: err.Error()})
				return
			} else {
				writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
				return
			}
		}
		writeJSON(w, http.StatusOK, struct{}{})
	case http.MethodDelete:
		id := r.FormValue("id")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: ErrEmptyId.Error()})
			return
		}
		err := db.DeleteTask(id)
		if err != nil {
			if errors.Is(err, db.ErrTaskNotFound) {
				writeJSON(w, http.StatusNotFound, ErrorResponse{Error: err.Error()})
				return
			} else {
				writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
				return
			}
		}
		writeJSON(w, http.StatusOK, struct{}{})
	}
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	now := r.FormValue("now")
	if now == "" {
		now = time.Now().Format(db.TimeFormat)
	}
	date := r.FormValue("date")
	if date == "" {
		http.Error(w, "empty date", http.StatusBadRequest)
		return
	}
	repeat := r.FormValue("repeat")
	if repeat == "" {
		http.Error(w, "empty repeat", http.StatusBadRequest)
		return
	}
	nowTime, err := time.Parse(db.TimeFormat, now)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	resp, err := NextDate(nowTime, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	io.WriteString(w, resp)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("writeJSON: failed to encode response: %v", err)
	}
}
