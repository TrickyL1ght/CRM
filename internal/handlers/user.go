package handlers

import (
	"CRM/internal/service"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type userRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func readUserRequest(c *gin.Context) (userRequest, bool) {
	var request userRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": "укажите логин и пароль"})
		return request, false
	}
	return request, true
}

func (h *Handlers) Register(c *gin.Context) {
	request, ok := readUserRequest(c)
	if !ok {
		return
	}
	err := h.service.Register(request.Login, request.Password)
	switch {
	case err == nil:
		c.Status(201)
	case errors.Is(err, service.ErrInvalidRegistration):
		c.JSON(400, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrLoginTaken):
		c.JSON(409, gin.H{"error": err.Error()})
	default:
		c.JSON(500, gin.H{"error": "не удалось создать пользователя"})
	}
}

func (h *Handlers) Login(c *gin.Context) {
	request, ok := readUserRequest(c)
	if !ok {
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
