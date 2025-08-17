package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Post struct {
	UserID int    `json:"userId"`
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func main() {

	myPost := Post{
		UserID: 1,
		ID:     123,
		Title:  "Post request",
		Body:   "1234567890",
	}

	jsonData, err := json.Marshal(myPost)
	if err != nil {
		fmt.Printf("Не удалось смаршалить структуру в джсон - %v", err)
	}

	resp, err := http.Post("https://httpbin.org/post ", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Ошибка при отправке post запроса - %v", err)
	}

	bytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Ошибка при чтении body из ответа - %v", err)
	}

	fmt.Println(string(bytes))
}
