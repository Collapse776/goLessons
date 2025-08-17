package handler

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

const HostURL = "127.0.0.1:8080/"

type CreateLinkRequest struct {
	Link string `json:"link"`
}

type Handler struct {
	db *pgx.Conn
}

func NewHandler(db *pgx.Conn) Handler {
	return Handler{
		db: db,
	}
}

func (h *Handler) CreateLink(c *gin.Context) {
	var shortLink string
	var exists bool
	var req CreateLinkRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, "У вас невалидный запрос")
		return
	}

	err = h.db.QueryRow(c, "SELECT EXISTS(SELECT 1 FROM links WHERE long_link = $1)", req.Link).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "Ошибка при проверке ссылки")
		return
	}

	if exists {
		err := h.db.QueryRow(c, "SELECT short_link FROM links WHERE long_link = $1", req.Link).Scan(&shortLink)
		if err != nil {
			c.JSON(http.StatusInternalServerError, "Ошибка при получении короткой ссылки")
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"short": HostURL + shortLink,
			"long":  req.Link,
		})
		return
	}

	for {
		b := make([]byte, 6)
		rand.Read(b)
		shortLink := base64.URLEncoding.EncodeToString(b)[:6]

		err = h.db.QueryRow(c, "SELECT EXISTS(SELECT 1 FROM links WHERE short_link = $1)", shortLink).Scan(&exists)
		if err != nil {
			c.JSON(http.StatusInternalServerError, "Ошибка при проверке ссылки")
			return
		}

		if !exists {
			break
		}
	}

	_, err = h.db.Exec(c, "INSERT INTO links (long_link, short_link) VALUES ($1, $2)", req.Link, shortLink)
	if err != nil {
		c.JSON(http.StatusInternalServerError, "Произошла ошибка, попробуйте позже")
	}

	c.JSON(http.StatusOK, gin.H{
		"short": HostURL + shortLink,
		"long":  req.Link,
	})
}

func (h *Handler) Redirect(c *gin.Context) {
	shortLink := c.Param("path")
	var longLink string
	row := h.db.QueryRow(c, "SELECT long_link FROM links WHERE short_link = $1", shortLink)
	err := row.Scan(&longLink)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, "Ссылка не найдена")
			return
		}
		c.JSON(http.StatusInternalServerError, "Произошла ошибка, попробуйте позже")
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, longLink)
}
