package handlers

import (
	"my-gin-app/internal/app/models"
	"my-gin-app/pkg/database"
	"my-gin-app/pkg/response"

	"github.com/gin-gonic/gin"
)

// GetUsers retrieves all users from the database.
func GetUsers(c *gin.Context) {
	var users []models.User

	if err := database.DB.Find(&users).Error; err != nil {
		response.Error(response.ERROR, "获取用户失败", c)
		return
	}

	response.Success(users, c)
}
