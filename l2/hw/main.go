package main

import (
	// "fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Post struct {
	ID    int
	Title string
	Body  string
}

func main() {
	r := gin.Default()
	r.GET("/greet/:user", func(c *gin.Context) {
		user := c.Param("user")
		output := "Привет, " + user

		c.String(http.StatusOK, output)
	})

	r.GET("/calc", func(c *gin.Context) {
		xStr := c.Query("x")
		yStr := c.Query("y")

		x, errX := strconv.Atoi(xStr)
		y, errY := strconv.Atoi(yStr)

		if errX != nil || errY != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Parameters x and y must be integers"})
			return
		}

		sum := x + y

		c.JSON(http.StatusOK, gin.H{"sum: ": sum})

	})

	r.Run()
}
