package server

import (
	"net/http"
	"os"

	"gp-13sprint/internal/auth"
	"gp-13sprint/internal/db"
)

type Database interface {
	AddTask(task *db.Task) (int64, error)
	GetTasks(searchValue string) ([]db.Task, error)
	GetTaskByID(id int) (*db.Task, error)
	UpdateTask(task *db.Task) error
	DoneTask(task *db.Task) error
	DeleteTask(id int) error
}

type Server struct {
	Serv *http.Server
	DB   Database
}

func New(database Database) *Server {
	s := &Server{DB: database}

	mux := http.NewServeMux()
	webDir := "web"
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	mux.HandleFunc("/api/nextdate", s.handleNextDate)
	mux.Handle("/api/task", auth.Auth(s.handleTask))
	mux.Handle("/api/tasks", auth.Auth(s.handleTasks))
	mux.Handle("/api/task/done", auth.Auth(s.handleDoneTask))
	mux.HandleFunc("/api/signin", auth.SignIn)

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	settings := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	s.Serv = settings
	return s
}
