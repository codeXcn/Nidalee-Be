package handlers

import (
	"my-gin-app/internal/app/services"
	"my-gin-app/pkg/response"

	"github.com/gin-gonic/gin"
)

// GetUsers gets all users.
func GetUsers(c *gin.Context) {
	users, err := services.GetAllUsers()
	if err != nil {
		response.Error(response.ERROR, "获取用户失败", c)
		return
	}

	response.Success(users, c)
}

// RegisterUser handles user registration requests.
func RegisterUser(c *gin.Context) {
	var input services.RegisterUserInput

	// 1. Bind and validate the request body
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(response.INVALID_PARAMS, err.Error(), c)
		return
	}

	// 2. Call the registration service
	user, err := services.Register(input)
	if err != nil {
		response.Error(response.ERROR, err.Error(), c)
		return
	}

	// 3. Return a success response
	response.Success(user, c)
}
