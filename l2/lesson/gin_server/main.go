package main

import (
	// "fmt"
	"github.com/gin-gonic/gin"
	"net/http"
)

type Post struct {
	ID    int
	Title string
	Body  string
}

func main() {
	r := gin.Default()
	r.POST("/posts", createPostHandler)

	r.Run()
}

var posts []Post

func createPostHandler(c *gin.Context) {
	var post Post
	err := c.BindJSON(&post)
	if err != nil {
		c.JSON(http.StatusBadRequest, "У вас невалидный запрос")
		return
	}

	posts = append(posts, post)
	c.JSON(http.StatusOK, gin.H{"posts_count": len(posts)})

}
