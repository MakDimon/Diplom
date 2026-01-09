package api

import (
	"diplom/pkg/db"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.TaskID //было Task
	var next string
	er := func(txt string) { //анонимная функция обработки ошибки, чтоб не повторять в цикле
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"` + txt + `"}`))
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8") //выставляем заголовок при любом результате

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil { //проверяем целостность JSON
		er("Ошибка при декодировании запроса")
		return
	}
	if len(task.Title) == 0 { //Проверяем наличие заголовка
		er("Отсутствует заголовок")
		return
	}
	now := time.Now()
	if task.Date == "" { //проверяем поле дата, если пустое- выставляем текущую
		task.Date = now.Format(layot)
	}
	t, err := time.Parse(layot, task.Date)
	if err != nil {
		er("Неправильный формат даты")
		return
	}
	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			er(err.Error())
			return
		}
	}
	if afterNow(now, t) { //функция в pkg/api/nextdate.go
		if len(task.Repeat) == 0 {
			// если правила повторения нет, то берём текущее число
			task.Date = now.Format(layot)
		} else { //знаю, что использовать else нежелательно, но так рекомендовано в задании
			// в противном случае, берём вычисленную ранее следующую дату
			task.Date = next
		}
	}
	id, err := db.AddTask(&task)
	if err != nil {
		er(err.Error())
		return
	}
	//если все удачно- возвращаем id
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"id":"` + fmt.Sprintf("%d", id) + `"}`))
}

func ChangeTask(w http.ResponseWriter, r *http.Request) {
	var task db.TaskID
	var next string
	er := func(txt string) { //анонимная функция обработки ошибки, чтоб не повторять в цикле
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"` + txt + `"}`))
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil { //проверяем целостность JSON
		er("Ошибка при декодировании запроса")
		return
	}
	if len(task.Title) == 0 { //Проверяем наличие заголовка
		er("Отсутствует заголовок")
		return
	}
	now := time.Now()
	if task.Date == "" { //проверяем поле дата, если пустое- выставляем текущую
		task.Date = now.Format(layot)
	}
	t, err := time.Parse(layot, task.Date)
	if err != nil {
		er("Неправильный формат даты")
		return
	}
	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			er(err.Error())
			return
		}
	}
	if afterNow(now, t) {
		if len(task.Repeat) == 0 {
			// если правила повторения нет, то берём текущее число
			task.Date = now.Format(layot)
		} else { //знаю, что использовать else нежелательно, но так рекомендовано в задании
			// в противном случае, берём вычисленную ранее следующую дату
			task.Date = next
		}
	}
	err = db.UpdateTask(task)
	if err != nil {
		er(err.Error())
		return
	}
	//если все удачно- возвращаем пустой JSON
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{}`))

}
