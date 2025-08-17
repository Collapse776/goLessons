package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type Post struct {
	ID    int
	Title string
	Body  string
}

var posts []Post

func main() {

	http.HandleFunc("/hello", postsHandler)
	http.ListenAndServe(":8085", nil)
}

func postsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Сюда можно только с методом POST", http.StatusMethodNotAllowed)
		return
	}

	responseBytes, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Error when readAll - ", err)
		http.Error(w, "Ошибка сервера. Попробуйте позже", http.StatusInternalServerError)
		return
	}

	fmt.Println(string(responseBytes))

	var post Post

	err = json.Unmarshal(responseBytes, &post)
	if err != nil {
		log.Println("error when Unmarshall - ", err)
		http.Error(w, "Ошибка в вашем запросе", http.StatusBadRequest)
		return
	}

	posts = append(posts, post)
	fmt.Fprintf(w, "Сейчас в БД %d постов\n", len(posts))

}
