package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"log"
	"net/http"
	"strconv"
)

type updatePostRequest struct {
	Title *string `json:"title"`
	Body  *string `json:"body"`
}

type Post struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

type Handler struct {
	db *pgx.Conn
}

func NewHandler(db *pgx.Conn) Handler {
	return Handler{
		db: db,
	}
}

func (h *Handler) CreatePost(c *gin.Context) {
	var post Post
	err := c.BindJSON(&post)
	if err != nil {
		c.JSON(http.StatusBadRequest, "У вас невалидный запрос")
		return
	}

	_, err = h.db.Exec(c, "insert into posts (title, body) values ($1, $2)", post.Title, post.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "Что то пошло не так")
		log.Println("error insert into posts: ", err)
	}

	c.JSON(http.StatusOK, post)
}

func (h *Handler) GetPosts(c *gin.Context) {
	rows, err := h.db.Query(c, "SELECT id, title, body FROM posts")
	if err != nil {
		c.JSON(http.StatusInternalServerError, "Что-то пошло не так")
		log.Println("error querying posts:", err)
		return
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var post Post
		err := rows.Scan(&post.ID, &post.Title, &post.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, "Ошибка при обработке данных")
			log.Println("error scanning post:", err)
			return
		}
		posts = append(posts, post)
	}

	c.JSON(http.StatusOK, posts)
}

func (h *Handler) GetPost(c *gin.Context) {
	strId := c.Param("id")
	id, err := strconv.Atoi(strId)
	if err != nil {
		c.JSON(http.StatusBadRequest, "Невалидный id")
		log.Println("error in GetPost in strconv.Atoi:", err)
		return
	}

	var post Post
	err = h.db.QueryRow(c, "SELECT id, title, body FROM posts WHERE id=$1", id).Scan(&post.ID, &post.Title, &post.Body)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, "Такого поста не существует")
		} else {
			c.JSON(http.StatusInternalServerError, "Что-то пошло не так")
			log.Println("error querying post by id:", err)
		}
		return
	}

	c.JSON(http.StatusOK, post)
}

func (h *Handler) DeletePost(c *gin.Context) {
	strId := c.Param("id")
	id, err := strconv.Atoi(strId)
	if err != nil {
		c.JSON(http.StatusBadRequest, "Невалидный id")
		log.Println("error in DeletePost in strconv.Atoi:", err)
		return
	}

	cmdTag, err := h.db.Exec(c, "DELETE FROM posts WHERE id=$1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "Что-то пошло не так")
		log.Println("error deleting post:", err)
		return
	}

	if cmdTag.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, "Такого поста не существует")
		return
	}

	c.JSON(http.StatusOK, "Пост удален")
}

func (h *Handler) UpdatePost(c *gin.Context) {
	strId := c.Param("id")
	id, err := strconv.Atoi(strId)
	if err != nil {
		c.JSON(http.StatusBadRequest, "Невалидный id")
		log.Println("error in UpdatePost in strconv.Atoi:", err)
		return
	}

	var updateReq updatePostRequest
	err = c.BindJSON(&updateReq)
	if err != nil {
		c.JSON(http.StatusBadRequest, "У вас невалидный запрос")
		return
	}

	query := "UPDATE posts SET"
	params := []interface{}{}
	paramIdx := 1

	if updateReq.Title != nil {
		query += " title=$" + strconv.Itoa(paramIdx)
		params = append(params, *updateReq.Title)
		paramIdx++
	}
	if updateReq.Body != nil {
		if len(params) > 0 {
			query += ","
		}
		query += " body=$" + strconv.Itoa(paramIdx)
		params = append(params, *updateReq.Body)
		paramIdx++
	}
	if len(params) == 0 {
		c.JSON(http.StatusBadRequest, "Нет полей для обновления")
		return
	}
	query += " WHERE id=$" + strconv.Itoa(paramIdx)
	params = append(params, id)

	cmdTag, err := h.db.Exec(c, query, params...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "Что-то пошло не так")
		log.Println("error updating post:", err)
		return
	}

	if cmdTag.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, "Такого поста не существует")
		return
	}

	var post Post
	err = h.db.QueryRow(c, "SELECT id, title, body FROM posts WHERE id=$1", id).Scan(&post.ID, &post.Title, &post.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "Ошибка при получении обновлённого поста")
		log.Println("error querying updated post:", err)
		return
	}

	c.JSON(http.StatusOK, post)
}
