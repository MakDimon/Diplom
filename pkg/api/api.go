package api

import (
	"log"
	"net/http"
	"time"
)

func HandlerNextDate(w http.ResponseWriter, r *http.Request) {
	// Получаем параметры запроса
	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	w.Header().Set("Content-Type", "application/json; charset=UTF-8") //указываем заголовок

	// Парсим время "now"
	now, err := time.Parse(layot, nowStr)
	if err != nil {
		log.Println("invalid 'now' parameter; use current time")
		now = time.Now()
	}
	nextDate, err := NextDate(now, date, repeat)
	if err != nil {
		log.Println(err) //на всякий случай выведем и на консоль
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(nextDate))
}
