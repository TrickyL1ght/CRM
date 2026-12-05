package handlers

import (
	"CRM/internal/model"
	"CRM/internal/service"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type loginRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *Handlers) Login(c *gin.Context) {
	var request loginRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": "укажите логин и пароль"})
		return
	}
	token, err := h.service.Login(request.Login, request.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "не удалось выполнить вход"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, gin.H{"token": token})
}

func (h *Handlers) RequireUser(c *gin.Context) {
	scheme, token, ok := strings.Cut(c.GetHeader("Authorization"), " ")
	if ok && strings.EqualFold(scheme, "Bearer") && token != "" {
		valid, err := h.service.HasSession(token)
		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{"error": "не удалось проверить сессию"})
			return
		}
		if valid {
			c.Set("sessionToken", token)
			c.Next()
			return
		}
	}
	c.AbortWithStatusJSON(401, gin.H{"error": "требуется вход"})
}

func (h *Handlers) Logout(c *gin.Context) {
	if err := h.service.Logout(c.GetString("sessionToken")); err != nil {
		c.JSON(500, gin.H{"error": "не удалось завершить сессию"})
		return
	}
	c.Status(204)
}

func (h *Handlers) CreateUser(c *gin.Context) {
	token := c.GetHeader("Authorization")

	client, err := h.service.GetUserByToken(token)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "message": "Ошибка при распознавании пользователя"})
		return
	}

	if !client.HasAdminRule {
		c.JSON(403, gin.H{"error": "Создание пользователей доступно только админам"})
		return
	}

	var request model.User
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": err.Error(),
			"message": "Ошибка при распознавании тела запроса"})
		return
	}

	err = h.service.CreateUser(request)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "message": "Ошибка при создании пользователя"})
		return
	}

	c.JSON(200, gin.H{"message": "Пользователь успешно создан"})
}
