package main

import (
	"fmt"
	"net/http"
	"strconv"
)

/* Go предоставляет стандартную библиотеку `net/http`, которая позволяет легко создавать HTTP-серверы. Вот основные **идеи**, которые нужно держать в голове:

1. HTTP-сервер "слушает" входящие запросы на каком-то адресе и порту (например, `localhost:8080`).
2. У каждого запроса есть метод (`GET`, `POST`, и др.) и путь (`/get`, `/post`).
3. Ты должен сопоставить каждый путь с функцией-обработчиком* которая решает, что делать с запросом.
4. Обработчик принимает два аргумента:
   - `http.ResponseWriter` — через него ты отправляешь ответ клиенту.
   - `http.Request` — в нём содержится **вся информация о запросе**: метод, заголовки, тело и т.д.
5. После настройки маршрутов ты запускаешь сервер с помощью `http.ListenAndServe`.*/

var counter int

/*
	http.ResponseWriter —  ответ клиенту ; *http.Request —  Чтение входящего запроса ( в нём содержится вся информация о запросе: метод, заголовки, тело и т.д.)
	имена переменных r — входящее письмо с запросом ; w — конверт для ответа клиенту

http.ResponseWriter — интерфейс из стандартной библиотеки Go
Через него мы формируем HTTP-ответ для клиента
*/
func GetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		fmt.Fprintln(w, "Counter равен", strconv.Itoa(counter))
	} else {
		fmt.Fprintln(w, "Поддерживается только метод GET")
	}
}

// http.ResponseWriter —  ответ клиенту ; *http.Request — в нём содержится вся информация о запросе: метод, заголовки, тело и т.д.
func PostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost { // http.MethodPost = "post"
		counter++
		fmt.Fprintln(w, "Counter увеличен на 1")
	} else {
		fmt.Fprintln(w, "Поддерживается только метод POST")
	}
}

/* через что отдаем ответ     запрос
func HandleFunc(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello world")
}*/

func main() {
	http.HandleFunc("/get", GetHandler)
	http.HandleFunc("/post", PostHandler)
	//                       адрес           обработчик
	http.ListenAndServe("localhost:8080", nil) //После настройки маршрутов ты запускаешь сервер с помощью http.ListenAndServe
}
