package handlers

import (
	"CRM/internal/service"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type loginRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type createUserRequest struct {
	Login        string `json:"login" binding:"required"`
	Password     string `json:"password" binding:"required"`
	HasAdminRule bool   `json:"hasAdminRule"`
}

func (h *Handlers) Login(c *gin.Context) {
	var request loginRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": "укажите логин и пароль"})
		return
	}
	token, hasAdminRule, err := h.service.Login(request.Login, request.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "не удалось выполнить вход"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, gin.H{"token": token, "is_admin": hasAdminRule})
}

func (h *Handlers) UserIsAdmin(c *gin.Context) {
	ok, err := h.service.UserIsAdmin(c.GetString("sessionToken"))
	if !ok {
		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{"error": err.Error(), "message": "Ошибка при проверке прав пользователя"})
			return
		}
		c.AbortWithStatusJSON(403, gin.H{"error": "Редактирование списка пользователей доступно только админам"})
		return
	}
	c.Next()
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
	var request createUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": err.Error(),
			"message": "Ошибка при распознавании тела запроса"})
		return
	}

	if err := h.service.CreateUser(request.Login, request.Password, request.HasAdminRule); err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "message": "Ошибка при создании пользователя"})
		return
	}

	c.JSON(200, gin.H{"message": "Пользователь успешно создан"})
}

func (h *Handlers) GetUserList(c *gin.Context) {
	userList, err := h.service.GetUserList()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "message": "Ошибка при формировании списка пользователей"})
		return
	}
	c.JSON(200, userList)
}

func (h *Handlers) DeleteUser(c *gin.Context) {
	userId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, map[string]string{"message": "Передан некорректный id"})
		return
	}

	err = h.service.DeleteUser(userId)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "message": "Ошибка при удалении пользователя"})
		return
	}
	c.JSON(200, gin.H{"message": "Пользователь успешно удален"})
}
