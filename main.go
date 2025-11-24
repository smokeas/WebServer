package main

import (
	"fmt"
	"net/http"
	"strconv"
)

var counter int

// http.ResponseWriter —  ответ клиенту ; *http.Request — в нём содержится вся информация о запросе: метод, заголовки, тело и т.д.
func GetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		fmt.Fprintln(w, "Counter равен", strconv.Itoa(counter))
	} else {
		fmt.Fprintln(w, "Поддерживается только метод GET")
	}
}

func PostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		counter++
		fmt.Fprintln(w, "Counter увеличен на 1")
	} else {
		fmt.Fprintln(w, "Поддерживается только метод POST")
	}
}

/*
func HandleFunc(w http.ResponseWriter , r *http.Request){
	fmt.Fprintln(w, "Hello world")
}*/

func main() {
	http.HandleFunc("/get", GetHandler)
	http.HandleFunc("/post", PostHandler)

	http.ListenAndServe("localhost:8080", nil) //После настройки маршрутов ты запускаешь сервер с помощью http.ListenAndServe
}
