package server

import (
	"bufio"
	"diplom/pkg/api"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func WebServr() {
	servr(portFind())
}

func servr(port int) {
	http.HandleFunc("GET /api/nextdate", api.HandlerNextDate) //pkg/api/api.go
	http.HandleFunc("POST /api/task", api.AddTaskHandler)     //pkg/api/addtask.go
	http.HandleFunc("GET /api/tasks", api.TasksHandler)       //pkg/api/tasks.go
	http.HandleFunc("GET /api/task", api.GetTask)             //pkg/api/tasks.go
	http.HandleFunc("PUT /api/task", api.ChangeTask)          //pkg/api/addtask.go
	http.HandleFunc("POST /api/task/done", api.TDone)         //pkg/api/tasks.go
	http.HandleFunc("DELETE /api/task", api.DelTask)          //pkg/api/tasks.go
	http.Handle("/", http.FileServer(http.Dir("./web")))
	fmt.Println("Сервер запущен на http://localhost" + ":" + strconv.Itoa(port))
	err := http.ListenAndServe(":"+strconv.Itoa(port), nil) // Запускаем сервер на порту port
	if err != nil {
		log.Fatal(err)
	}
}

// Функция читает и возвращает порт из файла settings.go Я решил сделать это через ascii-коды
func portFind() int {
	file, err := os.Open("./tests/settings.go")
	if err != nil {
		log.Println("settings file reading error, use default port 7540", err)
		return 7540
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for i := 1; i <= 3; i++ { //читаем строку 3 файла settings, содержащую номер порта
		scanner.Scan()
	}
	portstr := scanner.Text()
	if !strings.Contains(portstr, "var Port =") {
		log.Println("settings file crushed, use default port 7540")
		return 7540
	}
	port := 0
	digit := 1                                //порядок- множитель
	for i := len(portstr) - 1; i >= 10; i-- { //перебираем значения от конца строки до "="
		if portstr[i] >= 48 && portstr[i] <= 57 { //если ascii цифра- обрабатываем
			var j int = int(portstr[i] - 48) // переводим в цифру из ascii, также конвертируем в int ибо не вмещается
			port = port + j*digit            //собираем число из цифр путем сдвига на десятки
			digit *= 10                      //повышаем множитель
		}
	}
	if port == 0 || port > 65535 {
		log.Println("port is out of range 1-65535, use default port 7540")
		return 7540
	}
	return port
}
