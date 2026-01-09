package api

import (
	"diplom/pkg/db"
	"encoding/json"
	"net/http"
	"time"
)

type TasksResp struct {
	Tasks []db.TaskID `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	tasks, err := db.Tasks(50) // вызывает Tasks из pkg/db/task.go
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"` + err.Error() + `"}`))
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(TasksResp{Tasks: tasks})
}

func GetTask(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id") // получаем значение id
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	task, err := db.IDtask(id) // вызывает из pkg/db/task.go
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"` + err.Error() + `"}`))
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}

func TDone(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id") // получаем значение id
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	task, err := db.IDtask(id) // вызывает из pkg/db/task.go
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"` + err.Error() + `"}`))
		return
	}
	if task.Repeat != "" { //если есть условия повтора
		nextDate, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error":"` + err.Error() + `"}`))
			return
		}
		task.Date = nextDate
		err = db.UpdateTask(task)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error":"` + err.Error() + `"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
		return
	}
	err = db.DeleteTask(id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"` + err.Error() + `"}`))
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{}`))
}

func DelTask(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id") // получаем значение id
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	err := db.DeleteTask(id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"` + err.Error() + `"}`))
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{}`))
}
