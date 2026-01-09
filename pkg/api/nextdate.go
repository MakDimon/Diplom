package api

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const layot = "20060102"

// Функция принимает время, от которого ищется ближайшая дата; исходное время, от которого начинается отсчёт повторений; правило повторения.
// возвращает следующую дату в формате 20060102 и ошибку
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	//обязательно учесть отсутствие передачи now - тогда принять текущую дату
	if repeat == "" {
		return "", errors.New("'repeat' is empty")
	}
	date, err := time.Parse(layot, dstart)
	if err != nil {
		return "", err
	}
	if repeat == "y" {
		date = date.AddDate(1, 0, 0) //первая операция
		for afterNow(now, date) {    //если now>date прибавляем год
			date = date.AddDate(1, 0, 0)
		}
		return date.Format(layot), nil
	}
	if repeat[0] == 'd' {
		parts := strings.Split(repeat, " ")
		if len(parts) != 2 {
			return "", errors.New("'repeat' has wrong format after 'd'")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", errors.New("error during days parsing")
		}
		if days > 400 { //проверка на соответствие условиям- не более 400 дней
			return "", errors.New("more than 400 days set")
		}
		date = date.AddDate(0, 0, days) //первая операция
		for afterNow(now, date) {       //если now>date прибавляем год
			date = date.AddDate(0, 0, days)
		}
		return date.Format(layot), nil
	}
	return "", errors.New("'repeat' is incorrect")
}

func afterNow(now, date time.Time) bool {
	return now.Format(layot) > date.Format(layot)
}
