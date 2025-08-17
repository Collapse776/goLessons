package main

import (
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

	resp, err := http.Get("https://jsonplaceholder.typicode.com/posts")
	if err != nil {
		fmt.Printf("Произошла ошибка, err: %v\n", err)
		return
	}

	if resp.StatusCode != 200 {
		fmt.Printf("Ошибка. Код не 200, code %d", resp.StatusCode)
		return
	}

	bytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Ошибка. Не смогли прочитать тело ответа, err: %v", err)
		return
	}

	myPosts := []Post{}
	err = json.Unmarshal(bytes, &myPosts)
	if err != nil {
		fmt.Printf("Не смогли анмаршалить джсон в структуру, err: %v", err)
	}

	for _, v := range myPosts {
		fmt.Printf("%+v\n\n", v)
	}
}
