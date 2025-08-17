package main

import (
	"context"
	"crud/handler"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"log"
)

func main() {
	connString := "postgres://admin:admin@127.0.0.1:5432/mydb"
	conn, err := pgx.Connect(context.Background(), connString)
	if err != nil {
		log.Fatal("Ошибка при подключении к БД:", err)
	}

	r := gin.Default()

	postsHandler := handler.NewHandler(conn)

	r.POST("/posts", postsHandler.CreatePost)
	r.GET("/posts/:id", postsHandler.GetPost)
	r.GET("/posts", postsHandler.GetPosts)
	r.DELETE("/posts/:id", postsHandler.DeletePost)
	r.PUT("/posts/:id", postsHandler.UpdatePost)

	r.Run()
}
