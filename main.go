package main

import (
	"diplom/pkg/db"
	"diplom/pkg/server"
	"log"
)

func main() {
	err := db.Init("scheduler.db") //находится в /pkg/db/db.go , передаем имя файла БД
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()  //вызывает функцию закрытия базы данных из /pkg/db/db.go
	server.WebServr() // находится в /pkg/server/WebServer.go
}
